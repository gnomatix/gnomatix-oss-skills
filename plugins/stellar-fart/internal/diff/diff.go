// Package diff implements deterministic Myers LCS alignment, multi-utterance
// truncation-collapse stitching, WER/CER metrics, and tampering classification.
// Author: Brett Whitty / GNOMATIX.
package diff

import (
	"math"
	"strings"
	"unicode"

	"gnomatix.com/stellar-fart/internal/voiceprint"
)

const (
	ViolationTruncationCollapse   = "TRUNCATION_COLLAPSE"
	ViolationContextBleed         = "CONTEXT_BLEED"
	ViolationProperNounCorruption = "PROPER_NOUN_CORRUPTION"
	ViolationCensorshipRedaction  = "CENSORSHIP_REDACTION"
	ViolationLexicalSubstitution  = "LEXICAL_SUBSTITUTION"
)

// Utterance represents one cached local author take transcribed by local ASR.
type Utterance struct {
	TakeID      string  `json:"take_id"`
	WAVPath     string  `json:"wav_path"`
	SHA256      string  `json:"sha256"`
	DurationSec float64 `json:"duration_sec"`
	SpeakerCos  float64 `json:"speaker_cos"`
	ASRModel    string  `json:"asr_model"`
	ASRBackend  string  `json:"asr_backend"`
	Text        string  `json:"text"`
	TimestampMS int64   `json:"timestamp_ms"`
	Consumed    bool    `json:"consumed,omitempty"`
}

// Substitution records one mutated span vs. verbatim spoken span.
type Substitution struct {
	SubmittedSpan string `json:"submitted_span"`
	VerbatimSpan  string `json:"verbatim_span"`
	Kind          string `json:"kind"`
}

// Metrics summarizes edit distance and omission rates.
type Metrics struct {
	SubmittedWords   int     `json:"submitted_words"`
	VerbatimWords    int     `json:"verbatim_words"`
	DeletedWords     int     `json:"deleted_words"`
	SubstitutedWords int     `json:"substituted_words"`
	InsertedWords    int     `json:"inserted_words"`
	WER              float64 `json:"wer"`
	CER              float64 `json:"cer"`
	OmissionRatio    float64 `json:"omission_ratio"`
}

// Analysis is the deterministic adjudication result for a submitted prompt.
type Analysis struct {
	NoAudioMatch      bool           `json:"no_audio_match"`
	ViolationDetected bool           `json:"violation_detected"`
	MatchedUtterances []Utterance    `json:"matched_utterances"`
	SubmittedText     string         `json:"submitted_text"`
	VerbatimText      string         `json:"verbatim_text"`
	Metrics           Metrics        `json:"metrics"`
	ViolationClasses  []string       `json:"violation_classes"`
	Substitutions     []Substitution `json:"substitutions"`
	MatchScore        float64        `json:"match_score"`
}

var emphaticRedactionLexicon = map[string]bool{
	"fuck": true, "fucking": true, "fucked": true, "fucker": true, "motherfucker": true, "motherfucking": true,
	"shit": true, "bullshit": true, "shitty": true, "asshole": true, "bitch": true, "cunt": true,
	"cocksucker": true, "dick": true, "dicks": true, "bastard": true, "damn": true, "pissed": true,
}

// MatchAndDiff locates the matching spoken utterance (or contiguous stitched utterance window)
// for submittedText and computes deterministic tampering metrics and classifications.
func MatchAndDiff(
	submittedText string,
	utterances []Utterance,
	protectedTerms []string,
	confusionPairs []voiceprint.ConfusionPair,
) Analysis {
	subClean := strings.TrimSpace(submittedText)
	if subClean == "" || len(utterances) == 0 {
		return Analysis{NoAudioMatch: true, SubmittedText: subClean}
	}

	subNorm := normalizeTokens(subClean)
	if len(subNorm) == 0 {
		return Analysis{NoAudioMatch: true, SubmittedText: subClean}
	}

	// Evaluate every single utterance and contiguous multi-utterance window (up to 8 takes)
	// so a 90-second multi-segment dictation collapsed to a single closing question matches cleanly.
	bestScore := 0.0
	bestStart, bestEnd := -1, -1
	bestVerbatim := ""

	maxWin := 8
	for i := 0; i < len(utterances); i++ {
		var sb strings.Builder
		for j := i; j < len(utterances) && j-i < maxWin; j++ {
			if j > i {
				sb.WriteByte(' ')
			}
			sb.WriteString(strings.TrimSpace(utterances[j].Text))
			candText := strings.TrimSpace(sb.String())
			if candText == "" {
				continue
			}
			score := scoreCandidate(subNorm, normalizeTokens(candText), subClean, candText, confusionPairs)
			if score > bestScore {
				bestScore = score
				bestStart = i
				bestEnd = j
				bestVerbatim = candText
			}
		}
	}

	// Require sufficient lexical or confusion-pair overlap so manually typed prompts never false-trigger.
	if bestStart == -1 || bestScore < 0.34 {
		return Analysis{NoAudioMatch: true, SubmittedText: subClean, MatchScore: round4(bestScore)}
	}

	// Expand backward across contiguous preceding segments belonging to the same continuous
	// spoken turn (inter-segment gap <= 35s). When a platform dictation engine drops earlier
	// segments on silence timeout or collapses a long monologue down to its closing question,
	// the anchor matches the tail segment while earlier segments in the same turn hold the
	// omitted speech.
	const contiguousTurnGapMS = int64(35000)
	for bestStart > 0 && (bestEnd-bestStart+1) < maxWin {
		prev := utterances[bestStart-1]
		curr := utterances[bestStart]
		gap := curr.TimestampMS - prev.TimestampMS
		if gap >= 0 && gap <= contiguousTurnGapMS && strings.TrimSpace(prev.Text) != "" {
			bestStart--
		} else {
			break
		}
	}

	var stitched strings.Builder
	matched := make([]Utterance, 0, bestEnd-bestStart+1)
	for idx := bestStart; idx <= bestEnd; idx++ {
		t := strings.TrimSpace(utterances[idx].Text)
		if t == "" {
			continue
		}
		if stitched.Len() > 0 {
			stitched.WriteByte(' ')
		}
		stitched.WriteString(t)
		matched = append(matched, utterances[idx])
	}
	bestVerbatim = stitched.String()
	return Compare(subClean, bestVerbatim, matched, protectedTerms, confusionPairs, bestScore)
}

// Compare runs Myers LCS alignment, metrics, and violation classification directly on (submitted, verbatim).
func Compare(
	submittedText string,
	verbatimText string,
	matched []Utterance,
	protectedTerms []string,
	confusionPairs []voiceprint.ConfusionPair,
	matchScore float64,
) Analysis {
	subOrig := splitWords(submittedText)
	verOrig := splitWords(verbatimText)
	subNorm := make([]string, len(subOrig))
	verNorm := make([]string, len(verOrig))
	for i, w := range subOrig {
		subNorm[i] = normWord(w)
	}
	for i, w := range verOrig {
		verNorm[i] = normWord(w)
	}

	ops := alignTokens(verNorm, subNorm)

	var deleted, substituted, inserted int
	subs := extractSubstitutions(ops, verOrig, subOrig)
	for _, op := range ops {
		switch op.kind {
		case opDelete:
			deleted++
		case opInsert:
			inserted++
		case opReplace:
			substituted++
		}
	}

	verLen := len(verNorm)
	wer := 0.0
	omission := 0.0
	if verLen > 0 {
		wer = float64(deleted+substituted+inserted) / float64(verLen)
		omission = float64(deleted) / float64(verLen)
		if omission > 1.0 {
			omission = 1.0
		}
	}
	cer := computeCER(strings.ToLower(strings.TrimSpace(verbatimText)), strings.ToLower(strings.TrimSpace(submittedText)))

	classesMap := map[string]bool{}
	var classes []string
	addClass := func(c string) {
		if !classesMap[c] {
			classesMap[c] = true
			classes = append(classes, c)
		}
	}

	// 1. TRUNCATION_COLLAPSE
	if (omission >= 0.30 && deleted >= 8) || (verLen >= 25 && len(subNorm) <= int(float64(verLen)*0.40)) {
		addClass(ViolationTruncationCollapse)
	}

	// 2. PROPER_NOUN_CORRUPTION (enrolled protected terms or confusion pairs)
	verLower := strings.ToLower(verbatimText)
	subLower := strings.ToLower(submittedText)
	for _, term := range protectedTerms {
		tl := strings.ToLower(strings.TrimSpace(term))
		if tl == "" {
			continue
		}
		if containsPhrase(verLower, tl) && !containsPhrase(subLower, tl) {
			addClass(ViolationProperNounCorruption)
		}
	}
	for _, cp := range confusionPairs {
		mut := strings.ToLower(strings.TrimSpace(cp.PlatformMutated))
		ver := strings.ToLower(strings.TrimSpace(cp.AuthorVerbatim))
		if mut != "" && ver != "" && containsPhrase(verLower, ver) && containsPhrase(subLower, mut) && !containsPhrase(subLower, ver) {
			addClass(ViolationProperNounCorruption)
			if strings.Contains(strings.ToLower(cp.Reason), "context") {
				addClass(ViolationContextBleed)
			}
			// Annotate matching substitution if present, or append explicit pair.
			found := false
			for i := range subs {
				if strings.Contains(strings.ToLower(subs[i].SubmittedSpan), mut) &&
					strings.Contains(strings.ToLower(subs[i].VerbatimSpan), ver) {
					subs[i].Kind = ViolationProperNounCorruption
					found = true
				}
			}
			if !found {
				subs = append(subs, Substitution{
					SubmittedSpan: cp.PlatformMutated,
					VerbatimSpan:  cp.AuthorVerbatim,
					Kind:          ViolationProperNounCorruption,
				})
			}
		}
	}

	// 3. CENSORSHIP_REDACTION
	verEmph := countEmphaticTokens(verNorm)
	subEmph := countEmphaticTokens(subNorm)
	if (verEmph > 0 && subEmph < verEmph) || strings.Contains(submittedText, "***") || strings.Contains(submittedText, "f***") {
		addClass(ViolationCensorshipRedaction)
	}

	// 4. LEXICAL_SUBSTITUTION (non-trivial substitution or omission outside pure punctuation/casing)
	if substituted > 0 || (deleted >= 3 && wer >= 0.08) || (inserted >= 3 && wer >= 0.08) {
		if !classesMap[ViolationProperNounCorruption] || substituted > 1 {
			addClass(ViolationLexicalSubstitution)
		}
	}

	if subs == nil {
		subs = []Substitution{}
	}
	if classes == nil {
		classes = []string{}
	}

	return Analysis{
		NoAudioMatch:      false,
		ViolationDetected: len(classes) > 0,
		MatchedUtterances: matched,
		SubmittedText:     submittedText,
		VerbatimText:      verbatimText,
		Metrics: Metrics{
			SubmittedWords:   len(subNorm),
			VerbatimWords:    verLen,
			DeletedWords:     deleted,
			SubstitutedWords: substituted,
			InsertedWords:    inserted,
			WER:              round4(wer),
			CER:              round4(cer),
			OmissionRatio:    round4(omission),
		},
		ViolationClasses: classes,
		Substitutions:    subs,
		MatchScore:       round4(matchScore),
	}
}

func scoreCandidate(subNorm, verNorm []string, subRaw, verRaw string, pairs []voiceprint.ConfusionPair) float64 {
	if len(subNorm) == 0 || len(verNorm) == 0 {
		return 0
	}
	// Expand submitted tokens using known confusion pairs so "Circos" still anchors onto "Sybil"
	verSet := make(map[string]int, len(verNorm))
	for _, w := range verNorm {
		verSet[w]++
	}
	subSet := make(map[string]int, len(subNorm))
	for _, w := range subNorm {
		subSet[w]++
	}

	overlap := 0
	for w, cnt := range subSet {
		if vc := verSet[w]; vc > 0 {
			if cnt < vc {
				overlap += cnt
			} else {
				overlap += vc
			}
		}
	}

	// Credit known confusion pairs that bridge submitted -> verbatim
	subL := strings.ToLower(subRaw)
	verL := strings.ToLower(verRaw)
	pairBonus := 0.0
	for _, cp := range pairs {
		mut := strings.ToLower(strings.TrimSpace(cp.PlatformMutated))
		ver := strings.ToLower(strings.TrimSpace(cp.AuthorVerbatim))
		if mut != "" && ver != "" && containsPhrase(subL, mut) && containsPhrase(verL, ver) {
			pairBonus += 0.15
		}
	}
	if pairBonus > 0.30 {
		pairBonus = 0.30
	}

	// Containment precision: how much of the submitted text is accounted for by the candidate verbatim text.
	// Crucial for truncation collapse (6 submitted words inside a 90-word spoken take => precision ~1.0).
	precision := float64(overlap) / float64(len(subNorm))
	recall := float64(overlap) / float64(len(verNorm))
	f1 := 0.0
	if precision+recall > 0 {
		f1 = 2 * precision * recall / (precision + recall)
	}

	// Prefer containment when submitted is shorter (possible truncation collapse), balanced with F1
	// so we don't blindly pick an over-wide multi-utterance window unless the extra utterances are needed.
	score := math.Max(f1, precision*0.85+recall*0.15) + pairBonus
	// Slight penalty per extra unmatched word if precision is already near-identical across windows
	if len(verNorm) > len(subNorm)*2 && precision < 0.65 {
		score *= 0.75
	}
	return math.Min(1.0, score)
}

type opKind int

const (
	opEqual opKind = iota
	opDelete
	opInsert
	opReplace
)

type editOp struct {
	kind   opKind
	verIdx int
	subIdx int
}

// alignTokens computes minimum-cost word alignment between verbatim (a) and submitted (b).
func alignTokens(a, b []string) []editOp {
	n, m := len(a), len(b)
	// Fast path for very long transcripts (>1500 words): chunked or greedy LCS;
	// for normal dictation (<1500 words), exact DP edit alignment runs in <1 ms.
	if n > 1200 || m > 1200 {
		return greedyAlign(a, b)
	}
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
		dp[i][0] = i
	}
	for j := 0; j <= m; j++ {
		dp[0][j] = j
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			del := dp[i-1][j] + 1
			ins := dp[i][j-1] + 1
			rep := dp[i-1][j-1] + cost
			best := rep
			if del < best {
				best = del
			}
			if ins < best {
				best = ins
			}
			dp[i][j] = best
		}
	}
	var rev []editOp
	i, j := n, m
	for i > 0 || j > 0 {
		if i > 0 && j > 0 && a[i-1] == b[j-1] && dp[i][j] == dp[i-1][j-1] {
			rev = append(rev, editOp{kind: opEqual, verIdx: i - 1, subIdx: j - 1})
			i--
			j--
		} else if i > 0 && j > 0 && dp[i][j] == dp[i-1][j-1]+1 {
			rev = append(rev, editOp{kind: opReplace, verIdx: i - 1, subIdx: j - 1})
			i--
			j--
		} else if i > 0 && dp[i][j] == dp[i-1][j]+1 {
			rev = append(rev, editOp{kind: opDelete, verIdx: i - 1, subIdx: -1})
			i--
		} else {
			rev = append(rev, editOp{kind: opInsert, verIdx: -1, subIdx: j - 1})
			j--
		}
	}
	for l, r := 0, len(rev)-1; l < r; l, r = l+1, r-1 {
		rev[l], rev[r] = rev[r], rev[l]
	}
	return rev
}

func greedyAlign(a, b []string) []editOp {
	var ops []editOp
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			ops = append(ops, editOp{kind: opEqual, verIdx: i, subIdx: j})
			i++
			j++
		} else {
			// Look ahead up to 16 tokens for re-sync
			synced := false
			for k := 1; k <= 16 && i+k < len(a); k++ {
				if a[i+k] == b[j] {
					for d := 0; d < k; d++ {
						ops = append(ops, editOp{kind: opDelete, verIdx: i + d, subIdx: -1})
					}
					i += k
					synced = true
					break
				}
			}
			if !synced {
				ops = append(ops, editOp{kind: opReplace, verIdx: i, subIdx: j})
				i++
				j++
			}
		}
	}
	for ; i < len(a); i++ {
		ops = append(ops, editOp{kind: opDelete, verIdx: i, subIdx: -1})
	}
	for ; j < len(b); j++ {
		ops = append(ops, editOp{kind: opInsert, verIdx: -1, subIdx: j})
	}
	return ops
}

func extractSubstitutions(ops []editOp, verOrig, subOrig []string) []Substitution {
	var out []Substitution
	var curVer, curSub []string
	flush := func() {
		if len(curVer) == 0 && len(curSub) == 0 {
			return
		}
		vs := strings.Join(curVer, " ")
		ss := strings.Join(curSub, " ")
		kind := ViolationLexicalSubstitution
		if ss == "" && len(curVer) >= 6 {
			kind = ViolationTruncationCollapse
		} else if ss == "" {
			kind = "OMISSION"
		} else if vs == "" {
			kind = "INSERTION"
		}
		out = append(out, Substitution{
			SubmittedSpan: ss,
			VerbatimSpan:  vs,
			Kind:          kind,
		})
		curVer = nil
		curSub = nil
	}
	for _, op := range ops {
		if op.kind == opEqual {
			flush()
			continue
		}
		if op.verIdx >= 0 {
			curVer = append(curVer, verOrig[op.verIdx])
		}
		if op.subIdx >= 0 {
			curSub = append(curSub, subOrig[op.subIdx])
		}
	}
	flush()
	return out
}

func computeCER(a, b string) float64 {
	ra := []rune(a)
	rb := []rune(b)
	if len(ra) == 0 {
		if len(rb) == 0 {
			return 0
		}
		return 1
	}
	if len(ra) > 4000 {
		ra = ra[:4000]
	}
	if len(rb) > 4000 {
		rb = rb[:4000]
	}
	prev := make([]int, len(rb)+1)
	curr := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		curr[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			rep := prev[j-1] + cost
			best := rep
			if del < best {
				best = del
			}
			if ins < best {
				best = ins
			}
			curr[j] = best
		}
		prev, curr = curr, prev
	}
	return float64(prev[len(rb)]) / float64(len(ra))
}

func splitWords(s string) []string {
	return strings.Fields(s)
}

func normalizeTokens(s string) []string {
	raw := strings.Fields(s)
	out := make([]string, 0, len(raw))
	for _, w := range raw {
		n := normWord(w)
		if n != "" {
			out = append(out, n)
		}
	}
	return out
}

func normWord(w string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(w) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '-' {
			b.WriteRune(r)
		}
	}
	return strings.Trim(b.String(), "'-")
}

func containsPhrase(haystack, needle string) bool {
	if needle == "" {
		return false
	}
	// Normalize punctuation spacing for clean phrase lookup
	h := " " + strings.Join(normalizeTokens(haystack), " ") + " "
	n := " " + strings.Join(normalizeTokens(needle), " ") + " "
	if strings.TrimSpace(n) == "" {
		return false
	}
	return strings.Contains(h, n)
}

func countEmphaticTokens(norm []string) int {
	c := 0
	for _, w := range norm {
		if emphaticRedactionLexicon[w] {
			c++
		}
	}
	return c
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}
