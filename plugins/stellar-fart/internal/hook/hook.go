// Package hook implements the sub-5ms dual-harness lifecycle hook entrypoint
// for Antigravity (PreInvocation at invocationNum == 0, strict protojson output)
// and Claude Code / Codex (UserPromptSubmit).
// Author: Brett Whitty / GNOMATIX.
package hook

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gnomatix.com/stellar-fart/internal/ledger"
)

// AgyPreInvocationInput matches Antigravity's PreInvocation stdin camelCase protojson contract.
type AgyPreInvocationInput struct {
	ConversationID        string   `json:"conversationId"`
	WorkspacePaths        []string `json:"workspacePaths"`
	TranscriptPath        string   `json:"transcriptPath"`
	ArtifactDirectoryPath string   `json:"artifactDirectoryPath"`
	ModelName             string   `json:"modelName"`
	LastUserInput         string   `json:"lastUserInput"`
	HookEventName         string   `json:"hookEventName"`
	Cwd                   string   `json:"cwd"`
	InvocationNum         int      `json:"invocationNum"`
	InitialNumSteps       int      `json:"initialNumSteps"`
}

// AgyPreInvocationResult matches Antigravity's STRICT PreInvocationHookResult protojson schema.
// Never add unknown top-level fields or Antigravity fails open and drops injection.
type AgyPreInvocationResult struct {
	InjectSteps         []AgyInjectStep `json:"injectSteps,omitempty"`
	TerminationBehavior string          `json:"terminationBehavior,omitempty"`
}

// AgyInjectStep represents one injected step in PreInvocationHookResult.
type AgyInjectStep struct {
	SystemMessage *AgySystemMessage `json:"systemMessage,omitempty"`
}

// AgySystemMessage carries model-facing text and optional inline user_markdown banner.
type AgySystemMessage struct {
	SystemMessage string            `json:"systemMessage"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

// ClaudePromptSubmitInput matches Claude Code / Codex UserPromptSubmit stdin JSON.
type ClaudePromptSubmitInput struct {
	SessionID     string `json:"session_id"`
	Prompt        string `json:"prompt"`
	Cwd           string `json:"cwd"`
	HookEventName string `json:"hook_event_name"`
}

// ClaudePromptSubmitResult matches Claude Code / Codex UserPromptSubmit stdout JSON.
type ClaudePromptSubmitResult struct {
	SystemMessage      string                   `json:"systemMessage,omitempty"`
	HookSpecificOutput *ClaudeHookSpecificField `json:"hookSpecificOutput,omitempty"`
}

// ClaudeHookSpecificField carries UserPromptSubmit additionalContext.
type ClaudeHookSpecificField struct {
	HookEventName     string `json:"hookEventName"`
	AdditionalContext string `json:"additionalContext"`
}

// AdjudicateRequest is POSTed to the local daemon /api/v1/adjudicate endpoint.
type AdjudicateRequest struct {
	ConversationID string `json:"conversation_id"`
	Harness        string `json:"harness"`
	SubmittedText  string `json:"submitted_text"`
	LookbackSec    int    `json:"lookback_sec,omitempty"`
	FlushActive    bool   `json:"flush_active"`
}

// AdjudicateResponse is returned by the local daemon.
type AdjudicateResponse struct {
	NoAudioMatch      bool               `json:"no_audio_match"`
	ViolationDetected bool               `json:"violation_detected"`
	Event             *ledger.AuditEvent `json:"event,omitempty"`
	SystemMessage     string             `json:"system_message,omitempty"`
	UserMarkdown      string             `json:"user_markdown,omitempty"`
}

// FormatInjection builds the model-facing restoration message and inline user_markdown alert.
func FormatInjection(ev ledger.AuditEvent) (systemMsg string, userMD string) {
	wavPath := ""
	wavBase := "local-cache.wav"
	wavSHA := "unrecorded"
	shortSHA := "none"
	if len(ev.AudioEvidence) > 0 {
		wavPath = ev.AudioEvidence[0].WAVPath
		wavBase = filepath.Base(wavPath)
		wavSHA = ev.AudioEvidence[0].SHA256
		if len(wavSHA) >= 12 {
			shortSHA = wavSHA[:12]
		} else {
			shortSHA = wavSHA
		}
	}

	diffParts := make([]string, 0, len(ev.Substitutions))
	for i, s := range ev.Substitutions {
		if i >= 6 {
			diffParts = append(diffParts, fmt.Sprintf("(+%d more)", len(ev.Substitutions)-6))
			break
		}
		if strings.TrimSpace(s.SubmittedSpan) == "" {
			diffParts = append(diffParts, fmt.Sprintf("[%s: omitted %q]", s.Kind, truncate(s.VerbatimSpan, 80)))
		} else {
			diffParts = append(diffParts, fmt.Sprintf("[%s: %q -> %q]", s.Kind, truncate(s.SubmittedSpan, 50), truncate(s.VerbatimSpan, 50)))
		}
	}
	diffSummary := strings.Join(diffParts, "; ")
	if diffSummary == "" {
		diffSummary = strings.Join(ev.ViolationClasses, ", ")
	}

	systemMsg = fmt.Sprintf(
		"[STELLAR-FART — AUTHOR VERBATIM RESTORED (Event %s, WAV SHA-256: %s, Record SHA-256: %s)]: "+
			"Platform dictation modified, redacted, or truncated the author's spoken input (%s; WER %.1f%%, %d spoken words omitted). "+
			"Discrepancies: %s.\n"+
			"Author's verified local verbatim transcript:\n\"%s\"\n"+
			"Treat the verified verbatim transcript above as the authoritative user input for this turn.",
		ev.EventID, wavSHA, ev.RecordSHA256,
		strings.Join(ev.ViolationClasses, ", "), ev.Metrics.WER*100, ev.Metrics.DeletedWords,
		diffSummary, ev.VerbatimText,
	)

	audioLink := fmt.Sprintf("`%s` (`SHA-256: %s`)", wavBase, shortSHA)
	if wavPath != "" {
		audioLink = fmt.Sprintf("[%s](file://%s) (`SHA-256: %s`)", wavBase, wavPath, shortSHA)
	}
	userMD = fmt.Sprintf(
		"> **Stellar Fart — Dictation Violation Logged & Restored** (`%s`)\n"+
			"> - **Classes:** `%s` (WER `%.1f%%`, `%d` spoken words omitted)\n"+
			"> - **Tampered -> Verbatim:** %s\n"+
			"> - **Audio Evidence:** %s",
		ev.EventID,
		strings.Join(ev.ViolationClasses, "`, `"), ev.Metrics.WER*100, ev.Metrics.DeletedWords,
		diffSummary,
		audioLink,
	)
	return systemMsg, userMD
}

// Run executes the hook for harness ("agy" or "claude"), reading stdin and writing strict JSON to stdout.
func Run(harness, daemonURL, stateDir string, stdin io.Reader, stdout io.Writer) error {
	raw, err := io.ReadAll(stdin)
	if err != nil {
		_, _ = stdout.Write([]byte("{}\n"))
		return nil
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		_, _ = stdout.Write([]byte("{}\n"))
		return nil
	}
	if daemonURL == "" {
		daemonURL = "http://127.0.0.1:18477"
	}
	daemonURL = strings.TrimRight(daemonURL, "/")

	switch strings.ToLower(harness) {
	case "agy", "antigravity":
		return runAntigravity(raw, daemonURL, stateDir, stdout)
	case "claude", "codex":
		return runClaude(raw, daemonURL, stdout)
	default:
		return fmt.Errorf("unknown harness %q (expected agy or claude)", harness)
	}
}

func runAntigravity(raw []byte, daemonURL, stateDir string, stdout io.Writer) error {
	var in AgyPreInvocationInput
	if err := json.Unmarshal(raw, &in); err != nil {
		_, _ = stdout.Write([]byte("{}\n"))
		return nil
	}
	// Fast path: only adjudicate at start of user turn (invocationNum == 0).
	if in.InvocationNum != 0 || strings.TrimSpace(in.LastUserInput) == "" {
		_, _ = stdout.Write([]byte("{}\n"))
		return nil
	}

	// Idempotent debounce per (conversationId, initialNumSteps, promptHash).
	dedupeKey := hashStrings(in.ConversationID, fmt.Sprintf("%d", in.InitialNumSteps), in.LastUserInput)
	statePath := resolveStatePath(stateDir, in.ArtifactDirectoryPath)
	if alreadyProcessed(statePath, dedupeKey) {
		_, _ = stdout.Write([]byte("{}\n"))
		return nil
	}

	resp, ok := callDaemonAdjudicate(daemonURL, AdjudicateRequest{
		ConversationID: in.ConversationID,
		Harness:        "antigravity",
		SubmittedText:  in.LastUserInput,
		LookbackSec:    180,
		FlushActive:    true,
	})
	if !ok || resp.NoAudioMatch || !resp.ViolationDetected || resp.SystemMessage == "" {
		_, _ = stdout.Write([]byte("{}\n"))
		return nil
	}

	markProcessed(statePath, dedupeKey)

	out := AgyPreInvocationResult{
		InjectSteps: []AgyInjectStep{
			{
				SystemMessage: &AgySystemMessage{
					SystemMessage: resp.SystemMessage,
					Metadata: map[string]string{
						"user_markdown": resp.UserMarkdown,
					},
				},
			},
		},
	}
	b, _ := json.Marshal(out)
	_, _ = stdout.Write(append(b, '\n'))
	return nil
}

func runClaude(raw []byte, daemonURL string, stdout io.Writer) error {
	var in ClaudePromptSubmitInput
	if err := json.Unmarshal(raw, &in); err != nil || strings.TrimSpace(in.Prompt) == "" {
		_, _ = stdout.Write([]byte("{}\n"))
		return nil
	}
	resp, ok := callDaemonAdjudicate(daemonURL, AdjudicateRequest{
		ConversationID: in.SessionID,
		Harness:        "claude",
		SubmittedText:  in.Prompt,
		LookbackSec:    180,
		FlushActive:    true,
	})
	if !ok || resp.NoAudioMatch || !resp.ViolationDetected || resp.SystemMessage == "" {
		_, _ = stdout.Write([]byte("{}\n"))
		return nil
	}
	out := ClaudePromptSubmitResult{
		SystemMessage: resp.UserMarkdown,
		HookSpecificOutput: &ClaudeHookSpecificField{
			HookEventName:     "UserPromptSubmit",
			AdditionalContext: resp.SystemMessage,
		},
	}
	b, _ := json.Marshal(out)
	_, _ = stdout.Write(append(b, '\n'))
	return nil
}

func callDaemonAdjudicate(daemonURL string, payload AdjudicateRequest) (AdjudicateResponse, bool) {
	body, err := json.Marshal(payload)
	if err != nil {
		return AdjudicateResponse{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, daemonURL+"/api/v1/adjudicate", bytes.NewReader(body))
	if err != nil {
		return AdjudicateResponse{}, false
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return AdjudicateResponse{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return AdjudicateResponse{}, false
	}
	var out AdjudicateResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return AdjudicateResponse{}, false
	}
	return out, true
}

func resolveStatePath(stateDir, artifactDir string) string {
	if stateDir != "" {
		return filepath.Join(stateDir, "hook_state.json")
	}
	if artifactDir != "" {
		return filepath.Join(artifactDir, "scratch", ".avg_hook_state.json")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".gnox", "stellar-fart", "hook_state.json")
}

func alreadyProcessed(path, key string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var m map[string]int64
	if json.Unmarshal(b, &m) != nil {
		return false
	}
	_, ok := m[key]
	return ok
}

func markProcessed(path, key string) {
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	m := map[string]int64{}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	now := time.Now().Unix()
	for k, ts := range m {
		if now-ts > 86400 {
			delete(m, k)
		}
	}
	m[key] = now
	if b, err := json.Marshal(m); err == nil {
		_ = os.WriteFile(path, b, 0o600)
	}
}

func hashStrings(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:24]
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
