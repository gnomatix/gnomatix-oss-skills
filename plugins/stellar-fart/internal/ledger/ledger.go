// Package ledger implements an append-only SHA-256 hash-chained evidentiary ledger
// (violations.jsonl) and IEEE 2791-2020 BioCompute Object (BCO) dossier exporter.
// Author: Brett Whitty / GNOMATIX.
package ledger

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gnomatix.com/stellar-fart/internal/diff"
	"gnomatix.com/stellar-fart/internal/gemma"
	"gnomatix.com/stellar-fart/internal/voiceprint"
)

const GenesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

// AudioEvidence links one immutable local WAV recording into an audit record.
type AudioEvidence struct {
	TakeID      string  `json:"take_id"`
	WAVPath     string  `json:"wav_path"`
	SHA256      string  `json:"sha256"`
	DurationSec float64 `json:"duration_sec"`
	SpeakerCos  float64 `json:"speaker_cos"`
	ASRModel    string  `json:"asr_model"`
	ASRBackend  string  `json:"asr_backend"`
}

// AuditEvent matches schemas/audit-event.schema.json.
type AuditEvent struct {
	SchemaVersion    string              `json:"schema_version"`
	EventID          string              `json:"event_id"`
	TimestampUTC     string              `json:"timestamp_utc"`
	Harness          string              `json:"harness"`
	ConversationID   string              `json:"conversation_id"`
	ProfileID        string              `json:"profile_id"`
	AudioEvidence    []AudioEvidence     `json:"audio_evidence"`
	SubmittedText    string              `json:"submitted_text"`
	VerbatimText     string              `json:"verbatim_text"`
	Metrics          diff.Metrics        `json:"metrics"`
	ViolationClasses []string            `json:"violation_classes"`
	Substitutions    []diff.Substitution `json:"substitutions"`
	GemmaVerdict     gemma.Verdict       `json:"gemma_verdict"`
	Reinjected       bool                `json:"reinjected"`
	PrevRecordSHA256 string              `json:"prev_record_sha256"`
	RecordSHA256     string              `json:"record_sha256"`
}

// Store manages the append-only hash-chained JSONL ledger on disk.
type Store struct {
	mu   sync.Mutex
	path string
}

// NewStore opens or creates a ledger store at path.
func NewStore(path string) *Store {
	return &Store{path: path}
}

// Path returns the underlying JSONL file path.
func (s *Store) Path() string { return s.path }

// NewEventID generates a timestamped event identifier matching ^VDG-[0-9]{8}-[0-9]{6}-[a-f0-9]{6}$.
func NewEventID(now time.Time) string {
	var b [3]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("VDG-%s-%s", now.UTC().Format("20060102-150405"), hex.EncodeToString(b[:]))
}

// Append seals event with PrevRecordSHA256 and RecordSHA256 and appends it atomically.
func (s *Store) Append(ev AuditEvent) (AuditEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return AuditEvent{}, err
	}
	prevHash, err := s.lastHashLocked()
	if err != nil {
		return AuditEvent{}, err
	}
	now := time.Now().UTC()
	ev.SchemaVersion = "1.0.0"
	if ev.EventID == "" {
		ev.EventID = NewEventID(now)
	}
	if ev.TimestampUTC == "" {
		ev.TimestampUTC = now.Format(time.RFC3339Nano)
	}
	if ev.AudioEvidence == nil {
		ev.AudioEvidence = []AudioEvidence{}
	}
	if ev.ViolationClasses == nil {
		ev.ViolationClasses = []string{}
	}
	if ev.Substitutions == nil {
		ev.Substitutions = []diff.Substitution{}
	}
	if ev.GemmaVerdict.ToolCalls == nil {
		ev.GemmaVerdict.ToolCalls = []gemma.ToolCall{}
	}
	ev.PrevRecordSHA256 = prevHash
	ev.RecordSHA256 = ""
	ev.RecordSHA256 = computeRecordHash(ev)

	line, err := json.Marshal(ev)
	if err != nil {
		return AuditEvent{}, err
	}
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return AuditEvent{}, err
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return AuditEvent{}, err
	}
	return ev, nil
}

// List returns all recorded audit events in chronological order.
func (s *Store) List() ([]AuditEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listLocked()
}

// VerifyResult reports chain verification integrity.
type VerifyResult struct {
	Valid        bool   `json:"valid"`
	RecordCount  int    `json:"record_count"`
	HeadSHA256   string `json:"head_sha256"`
	FirstBadLine int    `json:"first_bad_line,omitempty"`
	Detail       string `json:"detail"`
}

// VerifyChain validates every hash link from GenesisHash to head.
func (s *Store) VerifyChain() (VerifyResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.Open(s.path)
	if os.IsNotExist(err) {
		return VerifyResult{Valid: true, RecordCount: 0, HeadSHA256: GenesisHash, Detail: "empty ledger"}, nil
	}
	if err != nil {
		return VerifyResult{}, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)
	expectedPrev := GenesisHash
	lineNo := 0
	count := 0
	for scanner.Scan() {
		lineNo++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" {
			continue
		}
		var ev AuditEvent
		if err := json.Unmarshal([]byte(raw), &ev); err != nil {
			return VerifyResult{
				Valid:        false,
				RecordCount:  count,
				HeadSHA256:   expectedPrev,
				FirstBadLine: lineNo,
				Detail:       fmt.Sprintf("line %d invalid JSON: %v", lineNo, err),
			}, nil
		}
		if ev.PrevRecordSHA256 != expectedPrev {
			return VerifyResult{
				Valid:        false,
				RecordCount:  count,
				HeadSHA256:   expectedPrev,
				FirstBadLine: lineNo,
				Detail:       fmt.Sprintf("line %d prev_record_sha256 mismatch: got %s want %s", lineNo, ev.PrevRecordSHA256, expectedPrev),
			}, nil
		}
		recorded := ev.RecordSHA256
		ev.RecordSHA256 = ""
		recomputed := computeRecordHash(ev)
		if recorded != recomputed {
			return VerifyResult{
				Valid:        false,
				RecordCount:  count,
				HeadSHA256:   expectedPrev,
				FirstBadLine: lineNo,
				Detail:       fmt.Sprintf("line %d record_sha256 mismatch (tampered record): got %s want %s", lineNo, recorded, recomputed),
			}, nil
		}
		expectedPrev = recorded
		count++
	}
	if err := scanner.Err(); err != nil {
		return VerifyResult{}, err
	}
	return VerifyResult{
		Valid:       true,
		RecordCount: count,
		HeadSHA256:  expectedPrev,
		Detail:      fmt.Sprintf("all %d hash-chained records verified intact", count),
	}, nil
}

// ExportResult lists generated evidentiary dossier files.
type ExportResult struct {
	OutDir      string       `json:"out_dir"`
	Markdown    string       `json:"markdown_path"`
	BCOJSON     string       `json:"bco_json_path"`
	ChainStatus VerifyResult `json:"chain_status"`
	EventCount  int          `json:"event_count"`
}

// ExportDossier emits EVIDENTIARY_DOSSIER.md and IEEE 2791-2020 bco_provenance.json.
func (s *Store) ExportDossier(outDir string, profile voiceprint.Profile) (ExportResult, error) {
	if err := os.MkdirAll(outDir, 0o700); err != nil {
		return ExportResult{}, err
	}
	verify, err := s.VerifyChain()
	if err != nil {
		return ExportResult{}, err
	}
	events, err := s.List()
	if err != nil {
		return ExportResult{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	mdPath := filepath.Join(outDir, "EVIDENTIARY_DOSSIER.md")
	bcoPath := filepath.Join(outDir, "bco_provenance.json")

	var md strings.Builder
	md.WriteString("# Stellar Fart — Transcription Integrity Evidentiary Dossier\n\n")
	md.WriteString(fmt.Sprintf("- **Generated (UTC):** `%s`\n", now))
	md.WriteString(fmt.Sprintf("- **Author / Rights Holder:** %s (`profile_id: %s`, jurisdiction: `%s`)\n", profile.AuthorName, profile.ProfileID, profile.Jurisdiction))
	md.WriteString("- **Statutory Context:** Authorship integrity & moral rights record (e.g., *Copyright Act*, R.S.C., 1985, c. C-42, s. 14.1 / s. 28.2)\n")
	md.WriteString(fmt.Sprintf("- **Ledger File:** `%s`\n", s.path))
	md.WriteString(fmt.Sprintf("- **Hash-Chain Status:** `%v` (`%d` records, head SHA-256: `%s`)\n", verify.Valid, verify.RecordCount, verify.HeadSHA256))
	md.WriteString(fmt.Sprintf("- **Personalized Adjudicator Model:** `%s`\n\n", profile.GemmaModel))

	md.WriteString("## Itemized Recorded Transcription Violations\n\n")
	if len(events) == 0 {
		md.WriteString("_No violations recorded in ledger._\n")
	}
	for i, ev := range events {
		md.WriteString(fmt.Sprintf("### %d. Event `%s` (`%s`, harness: `%s`)\n\n", i+1, ev.EventID, ev.TimestampUTC, ev.Harness))
		md.WriteString(fmt.Sprintf("- **Violation Classes:** `%s`\n", strings.Join(ev.ViolationClasses, "`, `")))
		md.WriteString(fmt.Sprintf("- **Metrics:** verbatim=`%d` words, submitted=`%d` words, deleted=`%d`, substituted=`%d`, WER=`%.2f%%`, CER=`%.2f%%`, omission=`%.2f%%`\n",
			ev.Metrics.VerbatimWords, ev.Metrics.SubmittedWords, ev.Metrics.DeletedWords, ev.Metrics.SubstitutedWords,
			ev.Metrics.WER*100, ev.Metrics.CER*100, ev.Metrics.OmissionRatio*100))
		md.WriteString(fmt.Sprintf("- **Record SHA-256:** `%s` (prev: `%s`)\n", ev.RecordSHA256, ev.PrevRecordSHA256))
		md.WriteString(fmt.Sprintf("- **FunctionGemma Adjudicator:** model=`%s`, invoked=`%v`, latency=`%d ms`, tool_calls=`%d`\n",
			ev.GemmaVerdict.Model, ev.GemmaVerdict.Invoked, ev.GemmaVerdict.LatencyMs, len(ev.GemmaVerdict.ToolCalls)))
		for _, ae := range ev.AudioEvidence {
			md.WriteString(fmt.Sprintf("- **Audio Evidence:** `%s` (`SHA-256: %s`, `%.2fs`, speaker_cos=`%.4f`, ASR=`%s` on `%s`)\n",
				ae.WAVPath, ae.SHA256, ae.DurationSec, ae.SpeakerCos, ae.ASRModel, ae.ASRBackend))
		}
		md.WriteString("\n**Platform Submitted Text (Mutated / Truncated):**\n\n```text\n" + ev.SubmittedText + "\n```\n\n")
		md.WriteString("**Author Local Verbatim Transcript (Restored):**\n\n```text\n" + ev.VerbatimText + "\n```\n\n")
		if len(ev.Substitutions) > 0 {
			md.WriteString("| Kind | Platform Submitted Span | Author Verbatim Span |\n|---|---|---|\n")
			for _, sub := range ev.Substitutions {
				md.WriteString(fmt.Sprintf("| `%s` | %s | %s |\n", sub.Kind, escPipe(sub.SubmittedSpan), escPipe(sub.VerbatimSpan)))
			}
			md.WriteByte('\n')
		}
	}
	if err := os.WriteFile(mdPath, []byte(md.String()), 0o600); err != nil {
		return ExportResult{}, err
	}

	// Build IEEE 2791-2020 BioCompute Object (BCO) JSON provenance file.
	inputs := []map[string]interface{}{}
	for _, ev := range events {
		for _, ae := range ev.AudioEvidence {
			inputs = append(inputs, map[string]interface{}{
				"uri": map[string]string{
					"uri":      "file://" + ae.WAVPath,
					"filename": filepath.Base(ae.WAVPath),
					"sha256":   ae.SHA256,
				},
			})
		}
	}
	mdSHA, _ := voiceprint.SHA256File(mdPath)
	bcoBody := map[string]interface{}{
		"object_id":    "urn:gnomatix:bco:stellar-fart:" + profile.ProfileID + ":" + verify.HeadSHA256[:12],
		"spec_version": "https://w3id.org/ieee/ieee-2791-schema/2791object.json",
		"provenance_domain": map[string]interface{}{
			"name":     "Stellar Fart — Dictation Integrity Evidentiary Dossier",
			"version":  "0.1.0",
			"created":  now,
			"modified": now,
			"license":  "BUSL-1.1",
			"contributors": []map[string]interface{}{
				{
					"name":         profile.AuthorName,
					"affiliation":  "GNOMATIX",
					"contribution": []string{"authoredBy", "curatedBy"},
				},
			},
		},
		"usability_domain": []string{
			"Auditable forensic comparison of local author-enrolled verbatim ASR against platform-submitted dictation text.",
			"Cryptographically hash-chained record linking raw local 16 kHz mono WAV recordings to detected rewrites, truncations, context bleeds, and redactions.",
		},
		"description_domain": map[string]interface{}{
			"keywords": []string{"stellar-fart", "dictation-integrity", "whisper.cpp", "functiongemma", "moral-rights", "provenance"},
			"pipeline_steps": []map[string]interface{}{
				{"step_number": 1, "name": "Local Shared-Mic PCM Capture", "description": "Non-exclusive 16 kHz mono WAV capture and SHA-256 sealing."},
				{"step_number": 2, "name": "Acoustic Voiceprint Gate", "description": "64-dim log-Mel/MFCC/F0 cosine similarity verification against enrolled author centroid."},
				{"step_number": 3, "name": "Local Verbatim ASR", "description": "Hardware-accelerated whisper-cli transcription seeded strictly with enrolled author lexicon."},
				{"step_number": 4, "name": "Myers Alignment & FunctionGemma Adjudication", "description": "Multi-utterance collapse stitching, deterministic Myers diff, and local Ollama FunctionGemma tool classification."},
				{"step_number": 5, "name": "Hash-Chained Ledger & Re-Injection", "description": "Append-only SHA-256 ledger write and PreInvocation/UserPromptSubmit verbatim restoration."},
			},
		},
		"execution_domain": map[string]interface{}{
			"script_driver": "gnomatix-stellar-fart",
			"software_prerequisites": []map[string]string{
				{"name": "stellar-fart", "version": "0.1.0"},
				{"name": "whisper-cli", "version": "1.8.4"},
				{"name": "ollama/functiongemma", "version": profile.GemmaModel},
			},
		},
		"parametric_domain": []map[string]string{
			{"param": "similarity_threshold", "value": fmt.Sprintf("%.4f", profile.SimilarityThreshold), "step": "2"},
			{"param": "gemma_model", "value": profile.GemmaModel, "step": "4"},
			{"param": "ledger_head_sha256", "value": verify.HeadSHA256, "step": "5"},
			{"param": "ledger_chain_valid", "value": fmt.Sprintf("%v", verify.Valid), "step": "5"},
		},
		"io_domain": map[string]interface{}{
			"input_subdomain": inputs,
			"output_subdomain": []map[string]interface{}{
				{
					"mediatype": "text/markdown",
					"uri": map[string]string{
						"uri":      "file://" + mdPath,
						"filename": filepath.Base(mdPath),
						"sha256":   mdSHA,
					},
				},
			},
		},
		"error_domain": map[string]interface{}{
			"empirical_error": map[string]interface{}{
				"record_count": verify.RecordCount,
				"chain_valid":  verify.Valid,
			},
			"algorithmic_error": map[string]interface{}{
				"voiceprint_intra_min_cos": profile.IntraSpeakerMinCos,
			},
		},
	}

	rawNoEtag, err := json.Marshal(bcoBody)
	if err != nil {
		return ExportResult{}, err
	}
	etagSum := sha256.Sum256(rawNoEtag)
	bcoBody["etag"] = hex.EncodeToString(etagSum[:])

	bcoBytes, err := json.MarshalIndent(bcoBody, "", "  ")
	if err != nil {
		return ExportResult{}, err
	}
	bcoBytes = append(bcoBytes, '\n')
	if err := os.WriteFile(bcoPath, bcoBytes, 0o600); err != nil {
		return ExportResult{}, err
	}

	return ExportResult{
		OutDir:      outDir,
		Markdown:    mdPath,
		BCOJSON:     bcoPath,
		ChainStatus: verify,
		EventCount:  len(events),
	}, nil
}

func (s *Store) lastHashLocked() (string, error) {
	events, err := s.listLocked()
	if err != nil {
		return "", err
	}
	if len(events) == 0 {
		return GenesisHash, nil
	}
	return events[len(events)-1].RecordSHA256, nil
}

func (s *Store) listLocked() ([]AuditEvent, error) {
	f, err := os.Open(s.path)
	if os.IsNotExist(err) {
		return []AuditEvent{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []AuditEvent
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)
	for scanner.Scan() {
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" {
			continue
		}
		var ev AuditEvent
		if err := json.Unmarshal([]byte(raw), &ev); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, scanner.Err()
}

func computeRecordHash(ev AuditEvent) string {
	ev.RecordSHA256 = ""
	b, _ := json.Marshal(ev)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func escPipe(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	if strings.TrimSpace(s) == "" {
		return "_(omitted)_"
	}
	return "`" + s + "`"
}
