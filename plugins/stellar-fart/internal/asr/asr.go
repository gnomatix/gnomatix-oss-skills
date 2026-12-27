// Package asr wraps local hardware-accelerated whisper-cli verbatim transcription.
// Author: Brett Whitty / GNOMATIX.
package asr

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Config defines the local (or remote SSH) whisper-cli execution settings.
type Config struct {
	WhisperBin    string
	ModelPath     string
	VADModelPath  string
	EnableVAD     bool
	Language      string
	Threads       int
	RemoteSSHHost string
}

// Result captures verbatim ASR output plus GPU/CPU backend telemetry.
type Result struct {
	Text       string `json:"text"`
	Backend    string `json:"backend"`
	Model      string `json:"model"`
	DurationMs int64  `json:"duration_ms"`
	Stderr     string `json:"stderr,omitempty"`
}

// ResolveDefaults locates the healthiest static whisper-cli binary and local GGML models.
func ResolveDefaults(preferredModel string) Config {
	home, _ := os.UserHomeDir()
	binCandidates := []string{
		filepath.Join(home, ".local/bin/whisper-cli"),
	}
	if p, err := exec.LookPath("whisper-cli"); err == nil {
		binCandidates = append(binCandidates, p)
	}
	binCandidates = append(binCandidates, "/usr/local/bin/whisper-cli", "/opt/homebrew/bin/whisper-cli")

	chosenBin := ""
	for _, c := range binCandidates {
		if c == "" {
			continue
		}
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			cmd := exec.Command(c, "-h")
			if err := cmd.Run(); err == nil {
				chosenBin = c
				break
			}
		}
	}

	modelCandidates := []string{}
	if preferredModel != "" {
		modelCandidates = append(modelCandidates, preferredModel)
	}
	modelCandidates = append(modelCandidates,
		filepath.Join(home, ".local/share/local-transcribe/models/ggml-large-v3-turbo-q8_0.bin"),
		"/usr/local/share/whisper/ggml-large-v3-turbo-q8_0.bin",
		"/usr/local/share/whisper/ggml-medium.bin",
		filepath.Join(home, ".local/share/whisper/ggml-medium.bin"),
		"/usr/local/share/whisper/ggml-base.bin",
		"/usr/local/share/whisper/ggml-tiny.bin",
	)
	chosenModel := ""
	for _, m := range modelCandidates {
		if m != "" {
			if st, err := os.Stat(m); err == nil && !st.IsDir() && st.Size() > 1024*1024 {
				chosenModel = m
				break
			}
		}
	}

	vadCandidates := []string{
		"/usr/local/share/whisper/ggml-silero-v5.1.2.bin",
		filepath.Join(home, ".local/share/whisper/ggml-silero-v5.1.2.bin"),
	}
	chosenVAD := ""
	for _, v := range vadCandidates {
		if st, err := os.Stat(v); err == nil && !st.IsDir() && st.Size() > 100*1024 {
			chosenVAD = v
			break
		}
	}

	return Config{
		WhisperBin:   chosenBin,
		ModelPath:    chosenModel,
		VADModelPath: chosenVAD,
		Language:     "en",
		Threads:      4,
	}
}

type whisperJSON struct {
	Transcription []struct {
		Text string `json:"text"`
	} `json:"transcription"`
}

// Transcribe runs local whisper-cli (or offloads over SSH when RemoteSSHHost is set)
// on wavPath using only the author's enrolled lexicon as a glossary prompt
// (zero chat-history bias, zero LLM cleanup).
func Transcribe(ctx context.Context, cfg Config, wavPath string, protectedTerms []string) (Result, error) {
	if strings.TrimSpace(cfg.RemoteSSHHost) != "" {
		return transcribeRemoteSSH(ctx, cfg, wavPath, protectedTerms)
	}
	if cfg.WhisperBin == "" {
		return Result{}, errors.New("working whisper-cli binary not found (run make build / install ~/.local/bin/whisper-cli)")
	}
	if cfg.ModelPath == "" {
		return Result{}, errors.New("local GGML Whisper model not found (expected /usr/local/share/whisper/ggml-medium.bin)")
	}
	tmpDir, err := os.MkdirTemp("", "avg-whisper-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(tmpDir)
	outPrefix := filepath.Join(tmpDir, "out")

	args := []string{
		"-m", cfg.ModelPath,
		"-f", wavPath,
		"-bo", "1",
		"-bs", "1",
		"-oj",
		"-of", outPrefix,
		"-t", fmt.Sprintf("%d", maxInt(1, cfg.Threads)),
	}
	if cfg.Language != "" {
		args = append(args, "-l", cfg.Language)
	}
	if cfg.EnableVAD && cfg.VADModelPath != "" {
		args = append(args, "--vad", "-vm", cfg.VADModelPath)
	}
	modelBase := strings.ToLower(filepath.Base(cfg.ModelPath))
	if len(protectedTerms) > 0 && !strings.Contains(modelBase, "tiny") {
		prompt := "Glossary: " + strings.Join(protectedTerms, ", ")
		if len(prompt) > 600 {
			prompt = prompt[:600]
		}
		args = append(args, "--prompt", prompt)
	}
	discreteAMDMac := runtime.GOOS == "darwin" && runtime.GOARCH == "amd64"
	if discreteAMDMac {
		args = append(args, "-nfa")
	}

	start := time.Now()
	cmd := exec.CommandContext(ctx, cfg.WhisperBin, args...)
	if discreteAMDMac {
		// Intel Mac discrete AMD Metal GPUs (e.g. RDNA1 Radeon Pro 5300M) lack native BF16
		// and simdgroup_mm; disabling BF16/fusion/concurrency/graph-optimize eliminates
		// decoder logit corruption and hangs while running natively on Metal GPU.
		cmd.Env = append(os.Environ(),
			"GGML_METAL_BF16_DISABLE=1",
			"GGML_METAL_FUSION_DISABLE=1",
			"GGML_METAL_CONCURRENCY_DISABLE=1",
			"GGML_METAL_GRAPH_OPTIMIZE_DISABLE=1",
		)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return Result{}, fmt.Errorf("whisper-cli failed: %w (stderr: %s)", err, trimLines(stderr.String(), 12))
	}
	elapsed := time.Since(start).Milliseconds()

	jsonPath := outPrefix + ".json"
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		return Result{}, fmt.Errorf("read whisper JSON output: %w", err)
	}
	var parsed whisperJSON
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Result{}, fmt.Errorf("parse whisper JSON output: %w", err)
	}
	parts := make([]string, 0, len(parsed.Transcription))
	for _, seg := range parsed.Transcription {
		t := strings.TrimSpace(seg.Text)
		if t == "" || strings.EqualFold(t, "[BLANK_AUDIO]") {
			continue
		}
		parts = append(parts, t)
	}
	text := cleanTranscript(strings.Join(parts, " "))
	return Result{
		Text:       text,
		Backend:    detectBackend(stderr.String()),
		Model:      filepath.Base(cfg.ModelPath),
		DurationMs: elapsed,
		Stderr:     trimLines(stderr.String(), 20),
	}, nil
}

func cleanTranscript(s string) string {
	fields := strings.Fields(s)
	return strings.TrimSpace(strings.Join(fields, " "))
}

func detectBackend(stderr string) string {
	for _, line := range strings.Split(stderr, "\n") {
		if strings.Contains(line, "ggml_metal_device_init: GPU name:") ||
			strings.Contains(line, "ggml_metal_init: found device:") {
			if idx := strings.LastIndex(line, ":"); idx != -1 {
				return "Metal (" + strings.TrimSpace(line[idx+1:]) + ")"
			}
		}
		if strings.Contains(line, "AMD Radeon") || strings.Contains(line, "Apple M") {
			return "Metal (" + strings.TrimSpace(line) + ")"
		}
	}
	if strings.Contains(stderr, "Metal") || strings.Contains(stderr, "ggml_metal") {
		return "Metal GPU"
	}
	return "CPU"
}

func trimLines(s string, maxLines int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) <= maxLines {
		return strings.TrimSpace(s)
	}
	return strings.Join(lines[len(lines)-maxLines:], "\n")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// transcribeRemoteSSH streams wavPath over stdin to a remote workstation (e.g. flip or megalith)
// so heavy Whisper transcription runs off-laptop without loading the local Mac.
func transcribeRemoteSSH(ctx context.Context, cfg Config, wavPath string, protectedTerms []string) (Result, error) {
	wavBytes, err := os.ReadFile(wavPath)
	if err != nil {
		return Result{}, fmt.Errorf("read wav for remote SSH ASR: %w", err)
	}
	lang := cfg.Language
	if lang == "" {
		lang = "en"
	}
	remoteScript := fmt.Sprintf(`set -euo pipefail
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
cat > "$TMP/in.wav"
if command -v whisper-cli >/dev/null 2>&1; then
  WBIN="$(command -v whisper-cli)"
elif [ -x "$HOME/.local/bin/whisper-cli" ]; then
  WBIN="$HOME/.local/bin/whisper-cli"
elif [ -x "$HOME/.local/share/local-transcribe/whisper/whisper-cli" ]; then
  WBIN="$HOME/.local/share/local-transcribe/whisper/whisper-cli"
else
  echo "remote whisper-cli not found" >&2
  exit 127
fi
MODEL=""
for m in "$HOME/.local/share/local-transcribe/models/ggml-large-v3-turbo-q8_0.bin" /usr/local/share/whisper/ggml-large-v3-turbo-q8_0.bin /usr/local/share/whisper/ggml-medium.bin "$HOME/.local/share/whisper/ggml-medium.bin" /usr/local/share/whisper/ggml-base.bin /usr/local/share/whisper/ggml-tiny.bin; do
  if [ -f "$m" ]; then MODEL="$m"; break; fi
done
[ -n "$MODEL" ] || { echo "remote GGML whisper model not found" >&2; exit 126; }
"$WBIN" -m "$MODEL" -f "$TMP/in.wav" -bo 1 -bs 1 -l %s -oj -of "$TMP/out" >/dev/null
cat "$TMP/out.json"
`, lang)

	start := time.Now()
	cmd := exec.CommandContext(ctx, "ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=5", cfg.RemoteSSHHost, remoteScript)
	cmd.Stdin = bytes.NewReader(wavBytes)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return Result{}, fmt.Errorf("remote SSH ASR on %s failed: %w (stderr: %s)", cfg.RemoteSSHHost, err, trimLines(stderr.String(), 10))
	}
	var parsed whisperJSON
	if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
		return Result{}, fmt.Errorf("parse remote whisper JSON from %s: %w", cfg.RemoteSSHHost, err)
	}
	parts := make([]string, 0, len(parsed.Transcription))
	for _, seg := range parsed.Transcription {
		t := strings.TrimSpace(seg.Text)
		if t == "" || strings.EqualFold(t, "[BLANK_AUDIO]") {
			continue
		}
		parts = append(parts, t)
	}
	return Result{
		Text:       cleanTranscript(strings.Join(parts, " ")),
		Backend:    "Remote SSH (" + cfg.RemoteSSHHost + ")",
		Model:      "remote-whisper",
		DurationMs: time.Since(start).Milliseconds(),
		Stderr:     trimLines(stderr.String(), 12),
	}, nil
}
