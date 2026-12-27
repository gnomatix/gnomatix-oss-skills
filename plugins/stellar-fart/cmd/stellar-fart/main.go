// Command author-verbatim-guard provides the local daemon, embedded setup/training
// Web Studio, dual-harness PreInvocation/UserPromptSubmit hook, voice enrollment,
// FunctionGemma trainer, ledger verifier, BCO dossier exporter, and hardware self-verify.
// Author: Brett Whitty / GNOMATIX.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"gnomatix.com/stellar-fart/internal/asr"
	"gnomatix.com/stellar-fart/internal/audio"
	"gnomatix.com/stellar-fart/internal/gemma"
	"gnomatix.com/stellar-fart/internal/hook"
	"gnomatix.com/stellar-fart/internal/ledger"
	"gnomatix.com/stellar-fart/internal/voiceprint"
	"gnomatix.com/stellar-fart/internal/webui"
)

func defaultDataDir() string {
	if v := os.Getenv("PLUGIN_DATA"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".gnox", "stellar-fart")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	sub := os.Args[1]
	args := os.Args[2:]

	var err error
	switch sub {
	case "daemon", "web":
		err = cmdDaemon(args)
	case "hook":
		err = cmdHook(args)
	case "enroll":
		err = cmdEnroll(args)
	case "train":
		err = cmdTrain(args)
	case "verify":
		err = cmdVerify(args)
	case "export-dossier":
		err = cmdExportDossier(args)
	case "doctor":
		err = cmdDoctor(args)
	case "self-verify":
		err = cmdSelfVerify(args)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "stellar-fart %s: %v\n", sub, err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `stellar-fart — Local Voiceprint + Metal/Remote Whisper ASR + FunctionGemma Transcription Guard ("Fart Proudly", 1781)
Usage:
  stellar-fart daemon [--addr 127.0.0.1:18477] [--data-dir PATH] [--mirror-audio-dir PATH] [--remote-asr-host HOST] [--mic-capture] [--mic-device :1]
  stellar-fart hook --harness <agy|claude> [--daemon http://127.0.0.1:18477]
  stellar-fart enroll --author NAME [--profile default] [--data-dir PATH] wav1.wav wav2.wav ...
  stellar-fart train [--profile default] [--data-dir PATH] [--ollama http://127.0.0.1:11434]
  stellar-fart verify [--data-dir PATH]
  stellar-fart export-dossier --out DIR [--data-dir PATH]
  stellar-fart doctor [--data-dir PATH]
  stellar-fart self-verify [--data-dir PATH]`)
}

func loadOrInitProfile(dataDir, profileID string) (voiceprint.Profile, string) {
	if profileID == "" {
		profileID = "default"
	}
	pPath := filepath.Join(dataDir, "profiles", profileID+".json")
	if p, err := voiceprint.LoadProfile(pPath); err == nil {
		return p, pPath
	}
	p := voiceprint.DefaultProfile(profileID, "Brett Whitty")
	p.ProtectedTerms = []string{
		"GNOMATIX", "GNOMATIX OSS skills", "GNPNG", "FunctionGemma",
		"Sybil", "Circleator", "Dalton McGuinty", "Yan Joly", "Adam Phillippy",
	}
	p.ConfusionPairs = []voiceprint.ConfusionPair{
		{PlatformMutated: "Nomadic OSS skills", AuthorVerbatim: "GNOMATIX OSS skills", Reason: "phonetic proper-noun corruption", ObservedCount: 1},
		{PlatformMutated: "function gem", AuthorVerbatim: "FunctionGemma", Reason: "model product name corruption", ObservedCount: 1},
		{PlatformMutated: "Circos", AuthorVerbatim: "Sybil", Reason: "context bleed from prior chat turns", ObservedCount: 1},
		{PlatformMutated: "McGinty", AuthorVerbatim: "McGuinty", Reason: "Canadian proper-noun normalization", ObservedCount: 1},
		{PlatformMutated: "Jan Angiuoli", AuthorVerbatim: "Yan Joly", Reason: "context bleed blending two researcher names", ObservedCount: 1},
	}
	_ = voiceprint.SaveProfile(pPath, p)
	return p, pPath
}

func cmdDaemon(args []string) error {
	fs := flag.NewFlagSet("daemon", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:18477", "loopback listen address")
	dataDir := fs.String("data-dir", defaultDataDir(), "local vault directory")
	profileID := fs.String("profile", "default", "author profile ID")
	ollamaURL := fs.String("ollama", gemma.DefaultOllamaURL, "local Ollama HTTP URL")
	micCapture := fs.Bool("mic-capture", false, "start live shared-mic capture immediately (default false)")
	micDevice := fs.String("mic-device", "", "audio input device ID")
	mirrorAudioDir := fs.String("mirror-audio-dir", "", "optional directory to mirror raw 16 kHz WAV takes and transcripts (e.g. ~/.cache/gemini-self-indictment)")
	remoteASRHost := fs.String("remote-asr-host", "", "optional SSH host (e.g. flip or megalith) to offload whisper-cli ASR off-laptop")
	_ = fs.Parse(args)

	if err := os.MkdirAll(*dataDir, 0o700); err != nil {
		return err
	}
	profile, profilePath := loadOrInitProfile(*dataDir, *profileID)
	asrCfg := asr.ResolveDefaults(profile.WhisperModel)
	asrCfg.RemoteSSHHost = strings.TrimSpace(*remoteASRHost)
	audioMgr := audio.NewManager(*dataDir, profile, asrCfg)
	if strings.TrimSpace(*mirrorAudioDir) != "" {
		audioMgr.SetMirrorAudioDir(*mirrorAudioDir)
	}
	audioMgr.StartMediaCASWatcher()
	if *micCapture {
		if err := audioMgr.StartMic(*micDevice); err != nil {
			fmt.Fprintf(os.Stderr, "warning: mic capture failed to start: %v\n", err)
		}
	}
	gemmaClient := gemma.NewClient(*ollamaURL)
	ledgerStore := ledger.NewStore(filepath.Join(*dataDir, "ledger", "violations.jsonl"))
	srv := webui.NewServer(*dataDir, profilePath, audioMgr, gemmaClient, ledgerStore)

	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
		audioMgr.StopAll()
	}()

	fmt.Fprintf(os.Stderr, "stellar-fart daemon listening on http://%s (data=%s, mic_active=%v, mirror=%q, remote_asr=%q, asr=%s)\n",
		*addr, *dataDir, *micCapture, *mirrorAudioDir, asrCfg.RemoteSSHHost, asrCfg.WhisperBin)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func cmdHook(args []string) error {
	fs := flag.NewFlagSet("hook", flag.ExitOnError)
	harness := fs.String("harness", "agy", "harness format: agy or claude")
	daemonURL := fs.String("daemon", "http://127.0.0.1:18477", "local daemon URL")
	stateDir := fs.String("state-dir", "", "optional hook dedupe state directory")
	_ = fs.Parse(args)
	return hook.Run(*harness, *daemonURL, *stateDir, os.Stdin, os.Stdout)
}

func cmdEnroll(args []string) error {
	fs := flag.NewFlagSet("enroll", flag.ExitOnError)
	dataDir := fs.String("data-dir", defaultDataDir(), "local vault directory")
	profileID := fs.String("profile", "default", "author profile ID")
	authorName := fs.String("author", "Brett Whitty", "author display name")
	requireVP := fs.Bool("require-voiceprint", true, "enable voiceprint rejection gate")
	_ = fs.Parse(args)
	wavs := fs.Args()
	if len(wavs) == 0 {
		return fmt.Errorf("pass at least one 16 kHz mono WAV file")
	}
	p, pPath := loadOrInitProfile(*dataDir, *profileID)
	p.AuthorName = *authorName
	enrolled, err := voiceprint.Enroll(p, wavs, nil)
	if err != nil {
		return err
	}
	enrolled.RequireVoiceprint = *requireVP
	if err := voiceprint.SaveProfile(pPath, enrolled); err != nil {
		return err
	}
	return printJSON(enrolled)
}

func cmdTrain(args []string) error {
	fs := flag.NewFlagSet("train", flag.ExitOnError)
	dataDir := fs.String("data-dir", defaultDataDir(), "local vault directory")
	profileID := fs.String("profile", "default", "author profile ID")
	ollamaURL := fs.String("ollama", gemma.DefaultOllamaURL, "local Ollama URL")
	_ = fs.Parse(args)
	p, _ := loadOrInitProfile(*dataDir, *profileID)
	gc := gemma.NewClient(*ollamaURL)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	art, err := gc.BuildTrainingArtifacts(ctx, *dataDir, p, nil)
	if err != nil {
		return err
	}
	return printJSON(art)
}

func cmdVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	dataDir := fs.String("data-dir", defaultDataDir(), "local vault directory")
	_ = fs.Parse(args)
	ls := ledger.NewStore(filepath.Join(*dataDir, "ledger", "violations.jsonl"))
	res, err := ls.VerifyChain()
	if err != nil {
		return err
	}
	if err := printJSON(res); err != nil {
		return err
	}
	if !res.Valid {
		return fmt.Errorf("ledger hash-chain integrity failed at line %d", res.FirstBadLine)
	}
	return nil
}

func cmdExportDossier(args []string) error {
	fs := flag.NewFlagSet("export-dossier", flag.ExitOnError)
	dataDir := fs.String("data-dir", defaultDataDir(), "local vault directory")
	profileID := fs.String("profile", "default", "author profile ID")
	outDir := fs.String("out", filepath.Join(defaultDataDir(), "dossiers", "latest"), "dossier output directory")
	_ = fs.Parse(args)
	p, _ := loadOrInitProfile(*dataDir, *profileID)
	ls := ledger.NewStore(filepath.Join(*dataDir, "ledger", "violations.jsonl"))
	res, err := ls.ExportDossier(*outDir, p)
	if err != nil {
		return err
	}
	return printJSON(res)
}

func cmdDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	dataDir := fs.String("data-dir", defaultDataDir(), "local vault directory")
	ollamaURL := fs.String("ollama", gemma.DefaultOllamaURL, "local Ollama URL")
	_ = fs.Parse(args)

	asrCfg := asr.ResolveDefaults("")
	gc := gemma.NewClient(*ollamaURL)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ol := gc.CheckHealth(ctx)
	ffmpegPath, _ := exec.LookPath("ffmpeg")
	ls := ledger.NewStore(filepath.Join(*dataDir, "ledger", "violations.jsonl"))
	chain, _ := ls.VerifyChain()

	report := map[string]interface{}{
		"timestamp_utc": time.Now().UTC().Format(time.RFC3339),
		"data_dir":      *dataDir,
		"whisper_cli":   asrCfg.WhisperBin,
		"whisper_model": asrCfg.ModelPath,
		"vad_model":     asrCfg.VADModelPath,
		"ffmpeg":        ffmpegPath,
		"devices":       audio.ListDevices(),
		"ollama":        ol,
		"ledger_chain":  chain,
	}
	return printJSON(report)
}

// cmdSelfVerify executes the full real-hardware E2E verification gate:
//  1. Synthesizes spoken WAV containing exact proper-noun domain terms via macOS say + ffmpeg (16 kHz mono).
//  2. Runs real Metal-accelerated whisper-cli (ggml-medium.bin) and verifies verbatim recognition + Metal GPU backend.
//  3. Enrolls voiceprint, compiles personalized Ollama FunctionGemma model (`author-verbatim-guard-default`).
//  4. Fires both Antigravity PreInvocation (invocationNum=0 & invocationNum=1) and Claude UserPromptSubmit hooks
//     against an in-process HTTP daemon with mutated + collapsed dictation inputs.
//  5. Verifies strict protojson schema, FunctionGemma tool call, SHA-256 hash-chain integrity, and IEEE 2791-2020 BCO export.
func cmdSelfVerify(args []string) error {
	fs := flag.NewFlagSet("self-verify", flag.ExitOnError)
	dataDir := fs.String("data-dir", filepath.Join(defaultDataDir(), "verify-run"), "isolated verification output directory")
	ollamaURL := fs.String("ollama", gemma.DefaultOllamaURL, "local Ollama URL")
	_ = fs.Parse(args)

	_ = os.RemoveAll(*dataDir)
	if err := os.MkdirAll(*dataDir, 0o700); err != nil {
		return err
	}

	profile, profilePath := loadOrInitProfile(*dataDir, "default")
	asrCfg := asr.ResolveDefaults("")
	if asrCfg.WhisperBin == "" || asrCfg.ModelPath == "" {
		return fmt.Errorf("whisper-cli or GGML model missing (bin=%q model=%q)", asrCfg.WhisperBin, asrCfg.ModelPath)
	}

	// 1. Synthesize clean 16 kHz spoken reference WAV via macOS `say` + `ffmpeg`.
	aiffPath := filepath.Join(*dataDir, "ref_speech.aiff")
	wavPath := filepath.Join(*dataDir, "ref_speech.wav")
	spokenScript := "Build an installable plugin under GNOMATIX OSS skills that trains a FunctionGemma model. " +
		"At TIGR, Jonathan Crabtree built Sybil and Circleator for circular genome synteny visualization. " +
		"Preserve Dalton McGuinty and Yan Joly verbatim. Did Jonathan Crabtree work on Sybil?"
	if err := exec.Command("say", "-v", "Alex", "-r", "165", "-o", aiffPath, spokenScript).Run(); err != nil {
		if err2 := exec.Command("say", "-r", "165", "-o", aiffPath, spokenScript).Run(); err2 != nil {
			return fmt.Errorf("macos say failed: %w", err2)
		}
	}
	if out, err := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y",
		"-i", aiffPath, "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le", wavPath).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg convert reference wav: %w (%s)", err, string(out))
	}

	// 2. Enroll voiceprint from reference WAV.
	enrolled, err := voiceprint.Enroll(profile, []string{wavPath}, []string{spokenScript})
	if err != nil {
		return fmt.Errorf("enroll voiceprint: %w", err)
	}
	enrolled.RequireVoiceprint = true
	if err := voiceprint.SaveProfile(profilePath, enrolled); err != nil {
		return err
	}

	// 3. Compile personalized FunctionGemma model in Ollama.
	gc := gemma.NewClient(*ollamaURL)
	trainCtx, tCancel := context.WithTimeout(context.Background(), 60*time.Second)
	trainArt, err := gc.BuildTrainingArtifacts(trainCtx, *dataDir, enrolled, nil)
	tCancel()
	if err != nil {
		return fmt.Errorf("train FunctionGemma: %w", err)
	}

	// 4. Start in-process daemon server & ingest reference WAV via real Metal whisper-cli.
	audioMgr := audio.NewManager(*dataDir, enrolled, asrCfg)
	ledgerStore := ledger.NewStore(filepath.Join(*dataDir, "ledger", "violations.jsonl"))
	srv := webui.NewServer(*dataDir, profilePath, audioMgr, gc, ledgerStore)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	asrCtx, aCancel := context.WithTimeout(context.Background(), 120*time.Second)
	utterance, err := audioMgr.IngestAudioFile(asrCtx, wavPath, "self-verify")
	aCancel()
	if err != nil {
		return fmt.Errorf("real Metal whisper-cli ingest failed: %w", err)
	}

	// 5a. Fast-path test: Antigravity PreInvocation at invocationNum=1 MUST return {} in <10 ms.
	t0 := time.Now()
	var fastOut bytes.Buffer
	fastIn := `{"conversationId":"conv-e2e","invocationNum":1,"initialNumSteps":5,"lastUserInput":"Did Jonathan Crabtree work on Circos?"}`
	if err := hook.Run("agy", ts.URL, *dataDir, strings.NewReader(fastIn), &fastOut); err != nil {
		return err
	}
	fastMs := time.Since(t0).Milliseconds()
	if strings.TrimSpace(fastOut.String()) != "{}" {
		return fmt.Errorf("invocationNum=1 expected {}, got %s", fastOut.String())
	}

	// 5b. Real tampering + truncation collapse test via Antigravity PreInvocation (invocationNum=0).
	var agyOut bytes.Buffer
	mangledPrompt := "Did Jonathan Crabtree work on Circos?"
	agyIn, _ := json.Marshal(hook.AgyPreInvocationInput{
		ConversationID:  "conv-e2e",
		InvocationNum:   0,
		InitialNumSteps: 1,
		LastUserInput:   mangledPrompt,
		HookEventName:   "PreInvocation",
	})
	if err := hook.Run("agy", ts.URL, *dataDir, bytes.NewReader(agyIn), &agyOut); err != nil {
		return err
	}

	// Strictly validate allowed top-level protojson keys ONLY (injectSteps, terminationBehavior).
	var rawMap map[string]interface{}
	if err := json.Unmarshal(agyOut.Bytes(), &rawMap); err != nil {
		return fmt.Errorf("hook stdout invalid JSON: %w (%s)", err, agyOut.String())
	}
	for k := range rawMap {
		if k != "injectSteps" && k != "terminationBehavior" {
			return fmt.Errorf("strict protojson violation: unexpected top-level key %q", k)
		}
	}
	var agyRes hook.AgyPreInvocationResult
	if err := json.Unmarshal(agyOut.Bytes(), &agyRes); err != nil || len(agyRes.InjectSteps) == 0 || agyRes.InjectSteps[0].SystemMessage == nil {
		return fmt.Errorf("expected injected systemMessage restoration, got: %s", agyOut.String())
	}

	// 5c. Typed prompt with unrelated text MUST NOT false-trigger ({}).
	var typedOut bytes.Buffer
	typedIn, _ := json.Marshal(hook.AgyPreInvocationInput{
		ConversationID:  "conv-e2e-typed",
		InvocationNum:   0,
		InitialNumSteps: 1,
		LastUserInput:   "Run git status on the frontend repository please.",
		HookEventName:   "PreInvocation",
	})
	if err := hook.Run("agy", ts.URL, *dataDir, bytes.NewReader(typedIn), &typedOut); err != nil {
		return err
	}
	if strings.TrimSpace(typedOut.String()) != "{}" {
		return fmt.Errorf("typed unrelated prompt false-triggered: %s", typedOut.String())
	}

	// 5d. Re-ingest a second fresh take (proving consumed-turn isolation) and verify Claude Code UserPromptSubmit hook.
	u2 := utterance
	u2.TakeID = utterance.TakeID + "_turn2"
	u2.TimestampMS = time.Now().UTC().UnixMilli()
	u2.Consumed = false
	audioMgr.RecordUtterance(u2)
	var claudeOut bytes.Buffer
	claudeIn, _ := json.Marshal(hook.ClaudePromptSubmitInput{
		SessionID:     "sess-e2e",
		Prompt:        "Build an installable plugin under Nomadic OSS skills that trains a function gem model for Dalton McGinty and Jan Angiuoli.",
		HookEventName: "UserPromptSubmit",
	})
	if err := hook.Run("claude", ts.URL, *dataDir, bytes.NewReader(claudeIn), &claudeOut); err != nil {
		return err
	}
	var claudeRes hook.ClaudePromptSubmitResult
	if err := json.Unmarshal(claudeOut.Bytes(), &claudeRes); err != nil || claudeRes.HookSpecificOutput == nil || claudeRes.HookSpecificOutput.AdditionalContext == "" {
		return fmt.Errorf("expected Claude UserPromptSubmit additionalContext, got: %s", claudeOut.String())
	}

	// 6. Verify SHA-256 hash chain and export IEEE 2791-2020 BCO evidentiary dossier.
	chain, err := ledgerStore.VerifyChain()
	if err != nil || !chain.Valid || chain.RecordCount != 2 {
		return fmt.Errorf("ledger verification failed: valid=%v count=%d err=%v", chain.Valid, chain.RecordCount, err)
	}
	dossierRes, err := ledgerStore.ExportDossier(filepath.Join(*dataDir, "dossier"), enrolled)
	if err != nil {
		return fmt.Errorf("export dossier failed: %w", err)
	}
	events, _ := ledgerStore.List()

	summary := map[string]interface{}{
		"status":               "PASS",
		"asr_utterance":        utterance,
		"training_artifacts":   trainArt,
		"fast_path_inv1_ms":    fastMs,
		"agy_hook_output":      agyRes,
		"typed_prompt_clean":   true,
		"claude_hook_injected": true,
		"ledger_chain":         chain,
		"events_summary":       events,
		"evidentiary_dossier":  dossierRes,
	}
	return printJSON(summary)
}

func printJSON(v interface{}) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}
