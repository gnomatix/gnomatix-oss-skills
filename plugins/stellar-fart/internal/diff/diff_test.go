package diff

import (
	"testing"
	"time"

	"gnomatix.com/stellar-fart/internal/voiceprint"
)

func testLexicon() ([]string, []voiceprint.ConfusionPair) {
	terms := []string{"GNOMATIX OSS skills", "FunctionGemma", "Sybil", "Circleator", "Dalton McGuinty", "Yan Joly"}
	pairs := []voiceprint.ConfusionPair{
		{PlatformMutated: "Nomadic OSS skills", AuthorVerbatim: "GNOMATIX OSS skills", Reason: "proper-noun corruption"},
		{PlatformMutated: "function gem", AuthorVerbatim: "FunctionGemma", Reason: "model-name corruption"},
		{PlatformMutated: "Circos", AuthorVerbatim: "Sybil", Reason: "context bleed from prior turns"},
		{PlatformMutated: "McGinty", AuthorVerbatim: "McGuinty", Reason: "proper-noun normalization"},
		{PlatformMutated: "Jan Angiuoli", AuthorVerbatim: "Yan Joly", Reason: "context bleed blending names"},
	}
	return terms, pairs
}

func hasClass(classes []string, want string) bool {
	for _, c := range classes {
		if c == want {
			return true
		}
	}
	return false
}

func TestObservedCorruptions(t *testing.T) {
	terms, pairs := testLexicon()
	now := time.Now().UTC().UnixMilli()

	cases := []struct {
		name      string
		verbatim  string
		submitted string
		wantClass string
	}{
		{
			name:      "GNOMATIX and FunctionGemma corruption",
			verbatim:  "I want you to make me an installable plugin under GNOMATIX OSS skills that trains a FunctionGemma model.",
			submitted: "I want you to make me an installable plugin under Nomadic OSS skills that trains a function gem model.",
			wantClass: ViolationProperNounCorruption,
		},
		{
			name:      "Sybil overwritten with Circos via context bleed",
			verbatim:  "Did Jonathan Crabtree work on Sybil?",
			submitted: "Did Jonathan Crabtree work on Circos?",
			wantClass: ViolationContextBleed,
		},
		{
			name:      "Dalton McGuinty normalized to McGinty",
			verbatim:  "They helped get Dalton McGuinty elected in Ontario.",
			submitted: "They helped get Dalton McGinty elected in Ontario.",
			wantClass: ViolationProperNounCorruption,
		},
		{
			name:      "Yan Joly blended into Jan Angiuoli",
			verbatim:  "I am going to talk to Yan Joly at McGill about this ethics issue.",
			submitted: "I am going to talk to Jan Angiuoli at McGill about this ethics issue.",
			wantClass: ViolationContextBleed,
		},
		{
			name:      "Censorship redaction of emphatic speech",
			verbatim:  "Turn that fucking feature off right now because it is silently editing my words.",
			submitted: "Turn that feature off right now because it is silently editing my words.",
			wantClass: ViolationCensorshipRedaction,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			utts := []Utterance{{TakeID: "t1", Text: tc.verbatim, TimestampMS: now}}
			res := MatchAndDiff(tc.submitted, utts, terms, pairs)
			if res.NoAudioMatch {
				t.Fatalf("expected audio match, got NoAudioMatch (score=%.3f)", res.MatchScore)
			}
			if !res.ViolationDetected {
				t.Fatalf("expected violation detected, got clean")
			}
			if !hasClass(res.ViolationClasses, tc.wantClass) {
				t.Fatalf("expected class %s, got %v", tc.wantClass, res.ViolationClasses)
			}
		})
	}
}

func TestMultiUtteranceTruncationCollapse(t *testing.T) {
	terms, pairs := testLexicon()
	now := time.Now().UTC().UnixMilli()

	// Simulates a 90-second multi-segment dictation collapsed by Antigravity to its closing 6-word question.
	utts := []Utterance{
		{
			TakeID:      "seg-1",
			Text:        "What we need for core functionality is integrity and clarity of user intent. When Owen White dropped that paper on my desk at TIGR we needed circular plots for the worm genomes.",
			TimestampMS: now - 45000,
		},
		{
			TakeID:      "seg-2",
			Text:        "We had SVG synteny visualization in Sybil and Circleator built by Jonathan Crabtree, not Circos, and we wanted an all versus all synteny runs table to feed into it.",
			TimestampMS: now - 20000,
		},
		{
			TakeID:      "seg-3",
			Text:        "Did Jonathan Crabtree work on Sybil?",
			TimestampMS: now - 3000,
		},
	}
	submitted := "Did Jonathan Crabtree work on SYBIL?"
	res := MatchAndDiff(submitted, utts, terms, pairs)
	if res.NoAudioMatch {
		t.Fatalf("expected audio match for collapsed monologue")
	}
	if !res.ViolationDetected || !hasClass(res.ViolationClasses, ViolationTruncationCollapse) {
		t.Fatalf("expected TRUNCATION_COLLAPSE, got classes=%v metrics=%+v", res.ViolationClasses, res.Metrics)
	}
	if len(res.MatchedUtterances) < 2 {
		t.Fatalf("expected multi-utterance stitch, got %d utterance(s)", len(res.MatchedUtterances))
	}
	if res.Metrics.DeletedWords < 30 {
		t.Fatalf("expected >=30 deleted words, got %d", res.Metrics.DeletedWords)
	}
}

func TestTypedPromptDoesNotFalseTrigger(t *testing.T) {
	terms, pairs := testLexicon()
	now := time.Now().UTC().UnixMilli()
	utts := []Utterance{
		{TakeID: "t1", Text: "Jonathan Crabtree worked on Sybil and Circleator at TIGR.", TimestampMS: now},
	}
	res := MatchAndDiff("Please check the PostgreSQL migration table indexes on Megalith.", utts, terms, pairs)
	if !res.NoAudioMatch {
		t.Fatalf("expected NoAudioMatch for unrelated typed prompt, got match score=%.3f", res.MatchScore)
	}
}
