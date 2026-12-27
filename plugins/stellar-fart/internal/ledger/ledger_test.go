package ledger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gnomatix.com/stellar-fart/internal/diff"
	"gnomatix.com/stellar-fart/internal/voiceprint"
)

func TestHashChainAndTamperDetection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "violations.jsonl")
	store := NewStore(path)

	ev1, err := store.Append(AuditEvent{
		Harness:          "antigravity",
		ConversationID:   "conv-1",
		ProfileID:        "default",
		SubmittedText:    "Did Jonathan Crabtree work on Circos?",
		VerbatimText:     "Did Jonathan Crabtree work on Sybil?",
		ViolationClasses: []string{diff.ViolationContextBleed},
		Reinjected:       true,
	})
	if err != nil {
		t.Fatalf("append 1: %v", err)
	}
	if ev1.PrevRecordSHA256 != GenesisHash {
		t.Fatalf("expected genesis prev hash, got %s", ev1.PrevRecordSHA256)
	}

	ev2, err := store.Append(AuditEvent{
		Harness:          "claude",
		ConversationID:   "conv-2",
		ProfileID:        "default",
		SubmittedText:    "Nomadic OSS skills",
		VerbatimText:     "GNOMATIX OSS skills",
		ViolationClasses: []string{diff.ViolationProperNounCorruption},
		Reinjected:       true,
	})
	if err != nil {
		t.Fatalf("append 2: %v", err)
	}
	if ev2.PrevRecordSHA256 != ev1.RecordSHA256 {
		t.Fatalf("broken link: %s != %s", ev2.PrevRecordSHA256, ev1.RecordSHA256)
	}

	res, err := store.VerifyChain()
	if err != nil || !res.Valid || res.RecordCount != 2 {
		t.Fatalf("expected valid chain of 2, got %+v err=%v", res, err)
	}

	// Export BCO dossier
	exp, err := store.ExportDossier(filepath.Join(dir, "dossier"), voiceprint.DefaultProfile("default", "Brett Whitty"))
	if err != nil {
		t.Fatalf("ExportDossier: %v", err)
	}
	if _, err := os.Stat(exp.Markdown); err != nil {
		t.Fatalf("missing dossier markdown: %v", err)
	}
	bcoRaw, err := os.ReadFile(exp.BCOJSON)
	if err != nil || !strings.Contains(string(bcoRaw), "https://w3id.org/ieee/ieee-2791-schema/2791object.json") {
		t.Fatalf("invalid BCO JSON: %v", err)
	}

	// Flip 1 character in the ledger and confirm VerifyChain detects tampering
	raw, _ := os.ReadFile(path)
	tampered := strings.Replace(string(raw), "Circos", "Circus", 1)
	_ = os.WriteFile(path, []byte(tampered), 0o600)

	bad, err := store.VerifyChain()
	if err != nil {
		t.Fatalf("VerifyChain err: %v", err)
	}
	if bad.Valid || bad.FirstBadLine != 1 {
		t.Fatalf("expected tamper detection on line 1, got %+v", bad)
	}
}
