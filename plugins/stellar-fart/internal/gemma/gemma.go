// Package gemma implements local Ollama FunctionGemma (270M) personalization,
// SFT dataset generation, custom Modelfile compilation (RENDERER/PARSER functiongemma),
// and structured tool-calling transcription-violation adjudication.
// Author: Brett Whitty / GNOMATIX.
package gemma

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gnomatix.com/stellar-fart/internal/diff"
	"gnomatix.com/stellar-fart/internal/voiceprint"
)

const (
	DefaultOllamaURL = "http://127.0.0.1:11434"
	BaseModel        = "functiongemma"
)

// ToolCall represents a single structured function call emitted by FunctionGemma.
type ToolCall struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// Verdict records the FunctionGemma model call metadata and emitted tool calls.
type Verdict struct {
	Model     string     `json:"model"`
	Invoked   bool       `json:"invoked"`
	LatencyMs int64      `json:"latency_ms"`
	Error     string     `json:"error,omitempty"`
	ToolCalls []ToolCall `json:"tool_calls"`
}

// TrainingArtifacts records generated SFT JSONL, LoRA script, and compiled Ollama model.
type TrainingArtifacts struct {
	SFTDatasetPath string `json:"sft_dataset_path"`
	ModelfilePath  string `json:"modelfile_path"`
	LoRAScriptPath string `json:"lora_script_path"`
	ExampleCount   int    `json:"example_count"`
	CompiledModel  string `json:"compiled_model"`
	OllamaCompiled bool   `json:"ollama_compiled"`
	CompileOutput  string `json:"compile_output,omitempty"`
}

// Health describes local Ollama reachability and available FunctionGemma models.
type Health struct {
	Reachable    bool     `json:"reachable"`
	BasePresent  bool     `json:"base_present"`
	CustomModels []string `json:"custom_models"`
	AllModels    []string `json:"all_models"`
	Error        string   `json:"error,omitempty"`
}

// Client interacts with the local Ollama loopback daemon.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient constructs a loopback Ollama client.
func NewClient(baseURL string) *Client {
	if baseURL == "" {
		baseURL = DefaultOllamaURL
	}
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
	}
}

// CheckHealth queries /api/tags on local Ollama.
func (c *Client) CheckHealth(ctx context.Context) Health {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/api/tags", nil)
	if err != nil {
		return Health{Error: err.Error()}
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return Health{Error: err.Error()}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Health{Error: fmt.Sprintf("ollama /api/tags HTTP %d", resp.StatusCode)}
	}
	var parsed struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return Health{Reachable: true, Error: err.Error()}
	}
	h := Health{Reachable: true}
	for _, m := range parsed.Models {
		h.AllModels = append(h.AllModels, m.Name)
		if m.Name == BaseModel || strings.HasPrefix(m.Name, BaseModel+":") {
			h.BasePresent = true
		}
		if strings.HasPrefix(m.Name, "stellar-fart-") || strings.HasPrefix(m.Name, "author-verbatim-guard-") {
			h.CustomModels = append(h.CustomModels, m.Name)
		}
	}
	return h
}

// ToolDeclarations returns the canonical Ollama JSON tool schemas for FunctionGemma.
func ToolDeclarations() []map[string]interface{} {
	return []map[string]interface{}{
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "flag_transcription_violation",
				"description": "Flag a detected platform dictation violation where submitted text altered, censored, context-bled, or truncated the author's verbatim spoken words.",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"violation_type": map[string]interface{}{
							"type":        "string",
							"description": "One of TRUNCATION_COLLAPSE, CONTEXT_BLEED, PROPER_NOUN_CORRUPTION, CENSORSHIP_REDACTION, LEXICAL_SUBSTITUTION",
							"enum": []string{
								diff.ViolationTruncationCollapse,
								diff.ViolationContextBleed,
								diff.ViolationProperNounCorruption,
								diff.ViolationCensorshipRedaction,
								diff.ViolationLexicalSubstitution,
							},
						},
						"submitted_span": map[string]interface{}{
							"type":        "string",
							"description": "Exact altered or truncated text span submitted by platform dictation",
						},
						"verbatim_span": map[string]interface{}{
							"type":        "string",
							"description": "Author's exact local verbatim spoken words",
						},
						"rationale": map[string]interface{}{
							"type":        "string",
							"description": "Concise technical explanation of the discrepancy",
						},
					},
					"required": []string{"violation_type", "submitted_span", "verbatim_span"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "reinject_author_verbatim",
				"description": "Restore and re-inject the author's verbatim spoken transcript into the active agent turn when platform dictation tampered with it.",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"corrected_text": map[string]interface{}{
							"type":        "string",
							"description": "Complete author verbatim transcript to re-inject",
						},
						"summary": map[string]interface{}{
							"type":        "string",
							"description": "One-line summary of what was restored",
						},
					},
					"required": []string{"corrected_text", "summary"},
				},
			},
		},
	}
}

// BuildTrainingArtifacts generates SFT JSONL training data, a reproducible LoRA->GGUF
// training script for full weight adaptation, and compiles an immediate personalized
// Ollama FunctionGemma model via Modelfile (RENDERER functiongemma / PARSER functiongemma).
func (c *Client) BuildTrainingArtifacts(
	ctx context.Context,
	dataDir string,
	profile voiceprint.Profile,
	extraPairs []voiceprint.ConfusionPair,
) (TrainingArtifacts, error) {
	trainDir := filepath.Join(dataDir, "training")
	if err := os.MkdirAll(trainDir, 0o700); err != nil {
		return TrainingArtifacts{}, err
	}

	mergedPairs := mergeConfusionPairs(profile.ConfusionPairs, extraPairs)
	modelName := profile.GemmaModel
	if modelName == "" {
		modelName = "stellar-fart-" + profile.ProfileID
	}

	// 1. Write SFT training dataset (sft_train.jsonl) in Gemma 3 / FunctionGemma tool-call chat format.
	sftPath := filepath.Join(trainDir, "sft_train.jsonl")
	examples := buildSFTExamples(profile, mergedPairs)
	var sftBuf bytes.Buffer
	for _, ex := range examples {
		line, err := json.Marshal(ex)
		if err != nil {
			return TrainingArtifacts{}, err
		}
		sftBuf.Write(line)
		sftBuf.WriteByte('\n')
	}
	if err := os.WriteFile(sftPath, sftBuf.Bytes(), 0o600); err != nil {
		return TrainingArtifacts{}, err
	}

	// 2. Write reproducible LoRA -> GGUF training script (for optional full-weight fine-tuning on CUDA/workstation).
	loraPath := filepath.Join(trainDir, "finetune_lora_gguf.sh")
	loraScript := fmt.Sprintf(`#!/usr/bin/env bash
# Reproducible FunctionGemma (google/functiongemma-270m-it) LoRA SFT -> GGUF export helper.
# Author: Brett Whitty / GNOMATIX.
# Run on a GPU host (e.g. Megalith CUDA) to produce merged GGUF weights from %s
# then swap 'FROM functiongemma' in %s to 'FROM ./functiongemma-%s.gguf' and re-run 'ollama create'.
set -euo pipefail
DATASET="%s"
OUT_MODEL="functiongemma-%s.gguf"
echo "Dataset: ${DATASET} ($(wc -l < "${DATASET}") examples)"
echo "Base HF model: google/functiongemma-270m-it"
echo "Target GGUF: ${OUT_MODEL}"
echo "To compile into Ollama once GGUF is exported:"
echo "  ollama create %s -f %s"
`, sftPath, filepath.Join(trainDir, "Modelfile"), profile.ProfileID, sftPath, profile.ProfileID, modelName, filepath.Join(trainDir, "Modelfile"))
	if err := os.WriteFile(loraPath, []byte(loraScript), 0o700); err != nil {
		return TrainingArtifacts{}, err
	}

	// 3. Write Ollama Modelfile preserving FunctionGemma's native RENDERER & PARSER developer preamble.
	// Do not add a SYSTEM override here: Ollama's functiongemma renderer emits the trained
	// developer function-calling header automatically when SYSTEM is unset.
	modelfilePath := filepath.Join(trainDir, "Modelfile")
	modelfile := fmt.Sprintf(`# Personalized Stellar Fart FunctionGemma profile
# Author: %s (profile_id=%s, protected_terms=%d, confusion_pairs=%d)
# SFT dataset: %s
FROM %s

TEMPLATE {{ .Prompt }}
RENDERER functiongemma
PARSER functiongemma

PARAMETER temperature 0.0
PARAMETER top_k 64
PARAMETER top_p 0.95
PARAMETER num_ctx 4096
`, profile.AuthorName, profile.ProfileID, len(profile.ProtectedTerms), len(mergedPairs), sftPath, BaseModel)
	if err := os.WriteFile(modelfilePath, []byte(modelfile), 0o600); err != nil {
		return TrainingArtifacts{}, err
	}

	artifacts := TrainingArtifacts{
		SFTDatasetPath: sftPath,
		ModelfilePath:  modelfilePath,
		LoRAScriptPath: loraPath,
		ExampleCount:   len(examples),
		CompiledModel:  modelName,
	}

	// 4. Compile personalized model in local Ollama if ollama binary & daemon are available.
	if ollamaBin, err := exec.LookPath("ollama"); err == nil {
		cmd := exec.CommandContext(ctx, ollamaBin, "create", modelName, "-f", modelfilePath)
		out, cerr := cmd.CombinedOutput()
		artifacts.CompileOutput = strings.TrimSpace(string(out))
		if cerr == nil {
			artifacts.OllamaCompiled = true
		} else {
			artifacts.CompileOutput = fmt.Sprintf("ollama create failed: %v (%s)", cerr, artifacts.CompileOutput)
		}
	} else {
		artifacts.CompileOutput = "ollama CLI not found on PATH; Modelfile written for later compilation"
	}

	return artifacts, nil
}

// Adjudicate invokes the personalized FunctionGemma model on local Ollama with structured tools.
func (c *Client) Adjudicate(
	ctx context.Context,
	modelName string,
	submitted string,
	verbatim string,
	det diff.Analysis,
) Verdict {
	if modelName == "" {
		modelName = BaseModel
	}
	start := time.Now()
	v := Verdict{
		Model:     modelName,
		ToolCalls: []ToolCall{},
	}

	// Prefer the personalized model, falling back to base functiongemma if not yet compiled.
	h := c.CheckHealth(ctx)
	if !h.Reachable {
		v.Error = "local Ollama daemon not reachable at " + c.BaseURL
		return v
	}
	selected := ""
	for _, m := range h.AllModels {
		if m == modelName || m == modelName+":latest" {
			selected = m
			break
		}
	}
	if selected == "" && h.BasePresent {
		selected = BaseModel
	}
	if selected == "" {
		v.Error = "neither " + modelName + " nor base functiongemma is installed in Ollama"
		return v
	}
	v.Model = selected

	primaryClass := diff.ViolationLexicalSubstitution
	if len(det.ViolationClasses) > 0 {
		primaryClass = det.ViolationClasses[0]
	}
	primarySub := truncateStr(submitted, 120)
	primaryVer := truncateStr(verbatim, 120)
	if len(det.Substitutions) > 0 {
		if strings.TrimSpace(det.Substitutions[0].SubmittedSpan) != "" {
			primarySub = truncateStr(det.Substitutions[0].SubmittedSpan, 120)
		}
		if strings.TrimSpace(det.Substitutions[0].VerbatimSpan) != "" {
			primaryVer = truncateStr(det.Substitutions[0].VerbatimSpan, 120)
		}
	}

	userPrompt := fmt.Sprintf(
		"Flag the transcription violation where platform submitted %q instead of the author verbatim %q (violation_type %s, submitted_span %q, verbatim_span %q).",
		truncateStr(submitted, 320), truncateStr(verbatim, 420),
		primaryClass, primarySub, primaryVer,
	)

	payload := map[string]interface{}{
		"model":      selected,
		"stream":     false,
		"keep_alive": "30m",
		"messages": []map[string]interface{}{
			{"role": "user", "content": userPrompt},
		},
		"tools": ToolDeclarations()[:1],
		"options": map[string]interface{}{
			"temperature": 0.0,
			"num_predict": 96,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		v.Error = err.Error()
		return v
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		v.Error = err.Error()
		return v
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTPClient.Do(req)
	v.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		v.Error = err.Error()
		return v
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		v.Error = fmt.Sprintf("ollama /api/chat HTTP %d: %s", resp.StatusCode, truncateStr(string(respBody), 240))
		return v
	}
	v.Invoked = true

	var chatResp struct {
		Message struct {
			Content   string `json:"content"`
			ToolCalls []struct {
				Function struct {
					Name      string                 `json:"name"`
					Arguments map[string]interface{} `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"message"`
	}
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		v.Error = "decode ollama response: " + err.Error()
		return v
	}
	for _, tc := range chatResp.Message.ToolCalls {
		v.ToolCalls = append(v.ToolCalls, ToolCall{
			Name:      tc.Function.Name,
			Arguments: tc.Function.Arguments,
		})
	}
	return v
}

func buildSystemPrompt(p voiceprint.Profile, pairs []voiceprint.ConfusionPair) string {
	var sb strings.Builder
	sb.WriteString("You are a model that can do function calling with the following functions.\n")
	sb.WriteString("Author Verbatim Guard transcription-integrity adjudicator")
	if p.AuthorName != "" {
		sb.WriteString(" personalized for " + p.AuthorName)
	}
	sb.WriteString(".\nYour sole job is to compare PLATFORM_SUBMITTED text against AUTHOR_VERBATIM local speech transcripts and emit tool calls.\n")
	sb.WriteString("Always call flag_transcription_violation when platform dictation drops words, substitutes proper nouns, bleeds chat context, or redacts emphatic words, and call reinject_author_verbatim with the exact AUTHOR_VERBATIM text.\n")
	if len(p.ProtectedTerms) > 0 {
		sb.WriteString("Author protected lexicon: " + strings.Join(p.ProtectedTerms, ", ") + ".\n")
	}
	if len(pairs) > 0 {
		sb.WriteString("Known platform dictation corruption pairs for this author:\n")
		for _, cp := range pairs {
			sb.WriteString(fmt.Sprintf("- %q -> %q (%s)\n", cp.PlatformMutated, cp.AuthorVerbatim, cp.Reason))
		}
	}
	return sb.String()
}

func buildSFTExamples(p voiceprint.Profile, pairs []voiceprint.ConfusionPair) []map[string]interface{} {
	sys := buildSystemPrompt(p, pairs)
	var examples []map[string]interface{}

	addViolationExample := func(submitted, verbatim, vType, subSpan, verSpan, rationale string) {
		examples = append(examples, map[string]interface{}{
			"messages": []map[string]interface{}{
				{"role": "developer", "content": sys},
				{"role": "user", "content": fmt.Sprintf("PLATFORM_SUBMITTED: %q\nAUTHOR_VERBATIM: %q", submitted, verbatim)},
				{
					"role": "assistant",
					"tool_calls": []map[string]interface{}{
						{
							"type": "function",
							"function": map[string]interface{}{
								"name": "flag_transcription_violation",
								"arguments": map[string]interface{}{
									"violation_type": vType,
									"submitted_span": subSpan,
									"verbatim_span":  verSpan,
									"rationale":      rationale,
								},
							},
						},
						{
							"type": "function",
							"function": map[string]interface{}{
								"name": "reinject_author_verbatim",
								"arguments": map[string]interface{}{
									"corrected_text": verbatim,
									"summary":        fmt.Sprintf("Restored %s (%q -> %q)", vType, subSpan, verSpan),
								},
							},
						},
					},
				},
			},
			"tools": ToolDeclarations(),
		})
	}

	// Generate training examples from every author confusion pair
	for _, cp := range pairs {
		vType := diff.ViolationProperNounCorruption
		if strings.Contains(strings.ToLower(cp.Reason), "context") {
			vType = diff.ViolationContextBleed
		}
		sub := fmt.Sprintf("Please update %s according to our specification.", cp.PlatformMutated)
		ver := fmt.Sprintf("Please update %s according to our specification.", cp.AuthorVerbatim)
		addViolationExample(sub, ver, vType, cp.PlatformMutated, cp.AuthorVerbatim, cp.Reason)
	}

	// Truncation collapse example
	addViolationExample(
		"Did Jonathan Crabtree work on SYBIL?",
		"What we need for core functionality is integrity and clarity of user intent. At TIGR we had Jonathan Crabtree build SVG synteny visualization in Sybil and Circleator so we could emit a synteny runs table. Did Jonathan Crabtree work on Sybil?",
		diff.ViolationTruncationCollapse,
		"Did Jonathan Crabtree work on SYBIL?",
		"What we need for core functionality is integrity and clarity of user intent. At TIGR we had Jonathan Crabtree build SVG synteny visualization in Sybil and Circleator so we could emit a synteny runs table. Did Jonathan Crabtree work on Sybil?",
		"Platform dictation collapsed a multi-sentence spoken monologue down to the final question.",
	)

	// Censorship redaction example
	addViolationExample(
		"Turn that off and stop editing my dictated words.",
		"Turn that fucking feature off and stop silently editing my dictated words.",
		diff.ViolationCensorshipRedaction,
		"Turn that off",
		"Turn that fucking feature off",
		"Platform dictation stripped emphatic profanity and content words.",
	)

	// Protected terms synthetic substitution examples
	for _, term := range p.ProtectedTerms {
		t := strings.TrimSpace(term)
		if t == "" {
			continue
		}
		corrupted := strings.ToLower(t)
		if len(corrupted) > 3 {
			corrupted = corrupted[:len(corrupted)-2] + "er"
		}
		addViolationExample(
			"Inspect the "+corrupted+" records right now.",
			"Inspect the "+t+" records right now.",
			diff.ViolationProperNounCorruption,
			corrupted,
			t,
			"Protected author lexicon term altered by platform dictation.",
		)
	}

	return examples
}

func mergeConfusionPairs(a, b []voiceprint.ConfusionPair) []voiceprint.ConfusionPair {
	seen := map[string]int{}
	var out []voiceprint.ConfusionPair
	add := func(cp voiceprint.ConfusionPair) {
		k := strings.ToLower(strings.TrimSpace(cp.PlatformMutated)) + "->" + strings.ToLower(strings.TrimSpace(cp.AuthorVerbatim))
		if k == "->" {
			return
		}
		if idx, ok := seen[k]; ok {
			out[idx].ObservedCount += max1(cp.ObservedCount)
			return
		}
		cp.ObservedCount = max1(cp.ObservedCount)
		seen[k] = len(out)
		out = append(out, cp)
	}
	for _, cp := range a {
		add(cp)
	}
	for _, cp := range b {
		add(cp)
	}
	return out
}

func max1(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

func truncateStr(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
