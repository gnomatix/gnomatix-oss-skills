// Package webui serves the local loopback Setup, Voice Enrollment, FunctionGemma
// Training, and Forensic Audit Studio (http://127.0.0.1:18477) plus JSON APIs.
// Author: Brett Whitty / GNOMATIX.
package webui

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gnomatix.com/stellar-fart/internal/audio"
	"gnomatix.com/stellar-fart/internal/diff"
	"gnomatix.com/stellar-fart/internal/gemma"
	"gnomatix.com/stellar-fart/internal/hook"
	"gnomatix.com/stellar-fart/internal/ledger"
	"gnomatix.com/stellar-fart/internal/voiceprint"
)

//go:embed assets/index.html
var embeddedFS embed.FS

// Server hosts the embedded Web Studio and local daemon RPC endpoints.
type Server struct {
	mu          sync.Mutex
	dataDir     string
	profilePath string
	audioMgr    *audio.Manager
	gemmaClient *gemma.Client
	ledgerStore *ledger.Store
	mux         *http.ServeMux
}

// NewServer constructs the loopback HTTP server and registers all routes.
func NewServer(dataDir, profilePath string, audioMgr *audio.Manager, gemmaClient *gemma.Client, ledgerStore *ledger.Store) *Server {
	s := &Server{
		dataDir:     dataDir,
		profilePath: profilePath,
		audioMgr:    audioMgr,
		gemmaClient: gemmaClient,
		ledgerStore: ledgerStore,
		mux:         http.NewServeMux(),
	}
	s.routes()
	return s
}

// Handler returns the http.Handler for testing or http.ListenAndServe.
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	s.mux.HandleFunc("/", s.handleIndex)
	s.mux.HandleFunc("/api/v1/status", s.handleStatus)
	s.mux.HandleFunc("/api/v1/profile", s.handleProfile)
	s.mux.HandleFunc("/api/v1/enroll/upload", s.handleEnrollUpload)
	s.mux.HandleFunc("/api/v1/enroll/finalize", s.handleEnrollFinalize)
	s.mux.HandleFunc("/api/v1/mic", s.handleMic)
	s.mux.HandleFunc("/api/v1/train", s.handleTrain)
	s.mux.HandleFunc("/api/v1/ingest-wav", s.handleIngestWAV)
	s.mux.HandleFunc("/api/v1/adjudicate", s.handleAdjudicate)
	s.mux.HandleFunc("/api/v1/test-adjudicate", s.handleTestAdjudicate)
	s.mux.HandleFunc("/api/v1/ledger", s.handleLedger)
	s.mux.HandleFunc("/api/v1/dossier/export", s.handleExportDossier)
	s.mux.HandleFunc("/api/v1/audio/", s.handleServeAudio)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	b, err := embeddedFS.ReadFile("assets/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	chain, _ := s.ledgerStore.VerifyChain()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"ok":                true,
		"data_dir":          s.dataDir,
		"profile":           s.audioMgr.GetProfile(),
		"audio":             s.audioMgr.Status(),
		"devices":           audio.ListDevices(),
		"ollama":            s.gemmaClient.CheckHealth(ctx),
		"ledger_chain":      chain,
		"recent_utterances": s.audioMgr.RecentUtterances(3600),
	})
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.audioMgr.GetProfile())
	case http.MethodPost, http.MethodPut:
		var req struct {
			AuthorName          string                     `json:"author_name"`
			Jurisdiction        string                     `json:"jurisdiction"`
			SimilarityThreshold float64                    `json:"similarity_threshold"`
			RequireVoiceprint   *bool                      `json:"require_voiceprint"`
			ProtectedTerms      []string                   `json:"protected_terms"`
			ConfusionPairs      []voiceprint.ConfusionPair `json:"confusion_pairs"`
			WhisperModel        string                     `json:"whisper_model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		p := s.audioMgr.GetProfile()
		if req.AuthorName != "" {
			p.AuthorName = req.AuthorName
		}
		if req.Jurisdiction != "" {
			p.Jurisdiction = req.Jurisdiction
		}
		if req.SimilarityThreshold >= 0.3 && req.SimilarityThreshold <= 0.99 {
			p.SimilarityThreshold = req.SimilarityThreshold
		}
		if req.RequireVoiceprint != nil {
			p.RequireVoiceprint = *req.RequireVoiceprint
		}
		if req.ProtectedTerms != nil {
			p.ProtectedTerms = cleanStrings(req.ProtectedTerms)
		}
		if req.ConfusionPairs != nil {
			p.ConfusionPairs = req.ConfusionPairs
		}
		if req.WhisperModel != "" {
			p.WhisperModel = req.WhisperModel
		}
		if err := voiceprint.SaveProfile(s.profilePath, p); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.audioMgr.SetProfile(p)
		writeJSON(w, http.StatusOK, p)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleEnrollUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, "multipart parse failed: "+err.Error())
		return
	}
	file, header, err := r.FormFile("audio")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "missing 'audio' form file")
		return
	}
	defer file.Close()
	promptText := strings.TrimSpace(r.FormValue("prompt_text"))

	enrollDir := filepath.Join(s.dataDir, "enrollment")
	if err := os.MkdirAll(enrollDir, 0o700); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	name := fmt.Sprintf("sample_%s_%s.wav", time.Now().UTC().Format("20060102-150405"), safeBase(header.Filename))
	wavPath := filepath.Join(enrollDir, name)
	raw, err := io.ReadAll(file)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.WriteFile(wavPath, raw, 0o600); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	// Validate 16 kHz WAV & compute embedding preview
	emb, dur, err := voiceprint.ExtractEmbeddingFromWAV(wavPath)
	if err != nil {
		_ = os.Remove(wavPath)
		writeErr(w, http.StatusBadRequest, "invalid 16 kHz PCM WAV: "+err.Error())
		return
	}
	sha, _ := voiceprint.SHA256File(wavPath)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"wav_path":      wavPath,
		"sha256":        sha,
		"duration_sec":  dur,
		"embedding_dim": len(emb),
		"prompt_text":   promptText,
	})
}

func (s *Server) handleEnrollFinalize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		WAVPaths          []string `json:"wav_paths"`
		Prompts           []string `json:"prompts"`
		RequireVoiceprint bool     `json:"require_voiceprint"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(req.WAVPaths) == 0 {
		// Auto-discover uploaded enrollment WAVs in enrollment/
		entries, _ := os.ReadDir(filepath.Join(s.dataDir, "enrollment"))
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".wav") {
				req.WAVPaths = append(req.WAVPaths, filepath.Join(s.dataDir, "enrollment", e.Name()))
			}
		}
	}
	p := s.audioMgr.GetProfile()
	enrolled, err := voiceprint.Enroll(p, req.WAVPaths, req.Prompts)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	enrolled.RequireVoiceprint = req.RequireVoiceprint
	if err := voiceprint.SaveProfile(s.profilePath, enrolled); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.audioMgr.SetProfile(enrolled)
	writeJSON(w, http.StatusOK, enrolled)
}

func (s *Server) handleMic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Action string `json:"action"` // "start" | "stop" | "flush"
		Device string `json:"device"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	switch req.Action {
	case "start":
		if err := s.audioMgr.StartMic(req.Device); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	case "stop":
		s.audioMgr.StopMic()
	case "flush":
		s.audioMgr.FlushActive(r.Context())
	default:
		writeErr(w, http.StatusBadRequest, "action must be start, stop, or flush")
		return
	}
	writeJSON(w, http.StatusOK, s.audioMgr.Status())
}

func (s *Server) handleTrain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Mine observed confusion pairs from recorded violations
	events, _ := s.ledgerStore.List()
	var observed []voiceprint.ConfusionPair
	for _, ev := range events {
		for _, sub := range ev.Substitutions {
			if strings.TrimSpace(sub.SubmittedSpan) != "" && strings.TrimSpace(sub.VerbatimSpan) != "" {
				observed = append(observed, voiceprint.ConfusionPair{
					PlatformMutated: sub.SubmittedSpan,
					AuthorVerbatim:  sub.VerbatimSpan,
					Reason:          "Observed " + sub.Kind + " in event " + ev.EventID,
					ObservedCount:   1,
				})
			}
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	artifacts, err := s.gemmaClient.BuildTrainingArtifacts(ctx, s.dataDir, s.audioMgr.GetProfile(), observed)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, artifacts)
}

func (s *Server) handleIngestWAV(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		WAVPath string `json:"wav_path"`
		Source  string `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.WAVPath == "" {
		writeErr(w, http.StatusBadRequest, "wav_path is required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	u, err := s.audioMgr.IngestAudioFile(ctx, req.WAVPath, req.Source)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleAdjudicate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req hook.AdjudicateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.FlushActive {
		flushCtx, cancel := context.WithTimeout(r.Context(), 2500*time.Millisecond)
		s.audioMgr.FlushActive(flushCtx)
		cancel()
	}
	lookback := req.LookbackSec
	if lookback <= 0 {
		lookback = 180
	}
	profile := s.audioMgr.GetProfile()
	utterances := s.audioMgr.RecentUtterances(lookback)
	analysis := diff.MatchAndDiff(req.SubmittedText, utterances, profile.ProtectedTerms, profile.ConfusionPairs)
	if analysis.NoAudioMatch {
		writeJSON(w, http.StatusOK, hook.AdjudicateResponse{NoAudioMatch: true})
		return
	}
	if !analysis.ViolationDetected {
		ids := make([]string, 0, len(analysis.MatchedUtterances))
		for _, u := range analysis.MatchedUtterances {
			ids = append(ids, u.TakeID)
		}
		s.audioMgr.MarkConsumed(ids)
		writeJSON(w, http.StatusOK, hook.AdjudicateResponse{NoAudioMatch: false, ViolationDetected: false})
		return
	}

	ev, sysMsg, userMD, err := s.finalizeViolation(r.Context(), req.Harness, req.ConversationID, profile, analysis, 9*time.Second)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	ids := make([]string, 0, len(analysis.MatchedUtterances))
	for _, u := range analysis.MatchedUtterances {
		ids = append(ids, u.TakeID)
	}
	s.audioMgr.MarkConsumed(ids)
	writeJSON(w, http.StatusOK, hook.AdjudicateResponse{
		NoAudioMatch:      false,
		ViolationDetected: true,
		Event:             &ev,
		SystemMessage:     sysMsg,
		UserMarkdown:      userMD,
	})
}

func (s *Server) handleTestAdjudicate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		SubmittedText string `json:"submitted_text"`
		VerbatimText  string `json:"verbatim_text"`
		LogToLedger   bool   `json:"log_to_ledger"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	profile := s.audioMgr.GetProfile()
	analysis := diff.Compare(req.SubmittedText, req.VerbatimText, nil, profile.ProtectedTerms, profile.ConfusionPairs, 1.0)
	if !analysis.ViolationDetected {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"violation_detected": false,
			"analysis":           analysis,
		})
		return
	}
	if req.LogToLedger {
		ev, sysMsg, userMD, err := s.finalizeViolation(r.Context(), "webui", "sandbox", profile, analysis, 8*time.Second)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"violation_detected": true,
			"analysis":           analysis,
			"event":              ev,
			"system_message":     sysMsg,
			"user_markdown":      userMD,
		})
		return
	}
	gCtx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	verdict := s.gemmaClient.Adjudicate(gCtx, profile.GemmaModel, req.SubmittedText, req.VerbatimText, analysis)
	cancel()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"violation_detected": true,
		"analysis":           analysis,
		"gemma_verdict":      verdict,
	})
}

func (s *Server) finalizeViolation(
	parentCtx context.Context,
	harness, convID string,
	profile voiceprint.Profile,
	analysis diff.Analysis,
	gemmaTimeout time.Duration,
) (ledger.AuditEvent, string, string, error) {
	gCtx, cancel := context.WithTimeout(parentCtx, gemmaTimeout)
	verdict := s.gemmaClient.Adjudicate(gCtx, profile.GemmaModel, analysis.SubmittedText, analysis.VerbatimText, analysis)
	cancel()

	// Merge any extra valid violation class flagged by FunctionGemma tool calls.
	classes := append([]string(nil), analysis.ViolationClasses...)
	seen := map[string]bool{}
	for _, c := range classes {
		seen[c] = true
	}
	for _, tc := range verdict.ToolCalls {
		if tc.Name == "flag_transcription_violation" {
			if vt, ok := tc.Arguments["violation_type"].(string); ok {
				switch vt {
				case diff.ViolationTruncationCollapse, diff.ViolationContextBleed,
					diff.ViolationProperNounCorruption, diff.ViolationCensorshipRedaction,
					diff.ViolationLexicalSubstitution:
					if !seen[vt] {
						seen[vt] = true
						classes = append(classes, vt)
					}
				}
			}
		}
	}

	audioEv := make([]ledger.AudioEvidence, 0, len(analysis.MatchedUtterances))
	for _, u := range analysis.MatchedUtterances {
		audioEv = append(audioEv, ledger.AudioEvidence{
			TakeID:      u.TakeID,
			WAVPath:     u.WAVPath,
			SHA256:      u.SHA256,
			DurationSec: u.DurationSec,
			SpeakerCos:  u.SpeakerCos,
			ASRModel:    u.ASRModel,
			ASRBackend:  u.ASRBackend,
		})
	}
	if harness == "" {
		harness = "antigravity"
	}

	ev, err := s.ledgerStore.Append(ledger.AuditEvent{
		Harness:          harness,
		ConversationID:   convID,
		ProfileID:        profile.ProfileID,
		AudioEvidence:    audioEv,
		SubmittedText:    analysis.SubmittedText,
		VerbatimText:     analysis.VerbatimText,
		Metrics:          analysis.Metrics,
		ViolationClasses: classes,
		Substitutions:    analysis.Substitutions,
		GemmaVerdict:     verdict,
		Reinjected:       true,
	})
	if err != nil {
		return ledger.AuditEvent{}, "", "", err
	}
	sysMsg, userMD := hook.FormatInjection(ev)
	return ev, sysMsg, userMD, nil
}

func (s *Server) handleLedger(w http.ResponseWriter, r *http.Request) {
	events, err := s.ledgerStore.List()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	verify, err := s.ledgerStore.VerifyChain()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"chain":  verify,
		"events": events,
	})
}

func (s *Server) handleExportDossier(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	outDir := filepath.Join(s.dataDir, "dossiers", "dossier-"+time.Now().UTC().Format("20060102-150405"))
	res, err := s.ledgerStore.ExportDossier(outDir, s.audioMgr.GetProfile())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleServeAudio(w http.ResponseWriter, r *http.Request) {
	// Serve only WAV files strictly inside $DATA_DIR/audio-cache or $DATA_DIR/enrollment
	rel := strings.TrimPrefix(r.URL.Path, "/api/v1/audio/")
	clean := filepath.Clean(rel)
	if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) || !strings.HasSuffix(strings.ToLower(clean), ".wav") {
		http.Error(w, "invalid audio path", http.StatusBadRequest)
		return
	}
	full := filepath.Join(s.dataDir, clean)
	absData, _ := filepath.Abs(s.dataDir)
	absFull, _ := filepath.Abs(full)
	if !strings.HasPrefix(absFull, absData+string(os.PathSeparator)) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	http.ServeFile(w, r, absFull)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]interface{}{"ok": false, "error": msg})
}

func cleanStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		t := strings.TrimSpace(s)
		if t != "" && !seen[strings.ToLower(t)] {
			seen[strings.ToLower(t)] = true
			out = append(out, t)
		}
	}
	return out
}

func safeBase(name string) string {
	base := filepath.Base(name)
	var b strings.Builder
	for _, r := range base {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if s == "" {
		return "take"
	}
	if len(s) > 24 {
		return s[:24]
	}
	return s
}
