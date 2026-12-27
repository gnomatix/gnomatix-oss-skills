---
name: stellar-fart
description: >-
  Local author-enrolled verbatim ASR (whisper-cli Metal/CUDA/CPU or SSH offload
  to flip/megalith) and personalized FunctionGemma dictation-integrity auditor.
  Use when enrolling a speaker voiceprint, training a per-author FunctionGemma
  discrepancy model in Ollama, auditing platform dictation rewrites, truncations,
  or redactions, verifying SHA-256 hash-chained violation ledgers, or exporting
  IEEE 2791-2020 BCO evidentiary dossiers.
---

# stellar-fart

![stellar-fart](../../assets/images/stellar-fart-banner.jpg)

`stellar-fart` — named after the NSA's `STELLAR WIND` bulk-surveillance program (and its May 26, 2011 USA PATRIOT Act renewal) plus Benjamin Franklin's 1781 satirical essay *"Fart Proudly"* (*A Letter to a Royal Academy About Farting*) — ensures that an author's dictated words reach AI coding harnesses intact without unauthorized platform rewriting, truncation collapse, or redaction, and logs cryptographically verifiable evidence backed by local custody of the raw audio.

## Architecture (Schema-First Modular Pipeline)

1. **Local Audio Custody (`internal/audio`):** Non-exclusive shared-microphone `16 kHz` mono `pcm_s16le` capture (`ffmpeg` CoreAudio/AVFoundation on macOS, PulseAudio/ALSA on Linux, DirectShow on Windows), optional mirroring to `--mirror-audio-dir` (e.g. `~/.cache/gemini-self-indictment`), and passive correlation with `~/.gemini/antigravity/media_cas/cas/`. Raw takes are stored `0600` with SHA-256 digests. Mic capture starts paused by default and activates only when enabled by the author.
2. **Author Voiceprint Gate (`internal/voiceprint`):** 64-dim acoustic speaker embedding (40-band log-Mel + 20 MFCC + F0/voicing profile) enrolled from calibration takes in the local Web Studio (`http://127.0.0.1:18477`). Rejects non-author room speech, media playback, and TTS audio.
3. **Local or Off-Laptop Verbatim ASR (`internal/asr`):** Runs statically linked Metal/CUDA/CPU `whisper-cli` (with verified RDNA1 discrete-Metal safe flags on Intel Macs) or streams WAVs over SSH via `--remote-asr-host <flip|megalith>` so heavy ASR runs off-laptop. Seeded strictly with the author's enrolled glossary (`protected_terms`), never chat history.
4. **Deterministic Diff + Personalized `FunctionGemma` (`internal/diff`, `internal/gemma`):**
   - Multi-utterance stitching catches long spoken monologues collapsed to a single closing sentence.
   - Deterministic edit alignment guarantees zero false negatives on word drops or protected lexicon corruptions.
   - Local Ollama `functiongemma` personalized via author `Modelfile` (`RENDERER functiongemma`, `PARSER functiongemma`) + `sft_train.jsonl` emits structured `flag_transcription_violation` tool calls.
5. **Dual-Harness Automatic Restoration (`internal/hook`):**
   - **Antigravity (`hooks.json` -> `PreInvocation`):** Exits `{}` in `<5 ms` when `invocationNum != 0`. At `invocationNum == 0`, compares `lastUserInput` against recent author utterances, logs any violation to the hash-chained ledger, displays an inline `metadata.user_markdown` alert, and injects the verified spoken transcript into `systemMessage`.
   - **Claude Code / Codex (`hooks/hooks.json` -> `UserPromptSubmit`):** Emits `hookSpecificOutput.additionalContext` and `systemMessage`.
6. **Hash-Chained Evidentiary Ledger & BCO Dossier (`internal/ledger`):** Appends SHA-256 linked records to `ledger/violations.jsonl` and exports `EVIDENTIARY_DOSSIER.md` + `bco_provenance.json` (IEEE 2791-2020).

## Quick Operations

- **Check prerequisites:** `make doctor` (or `./hooks/bin/stellar-fart-<os>-<arch> doctor`)
- **Start local Setup & Audit Studio:** `make daemon-start` (or `./hooks/bin/stellar-fart-<os>-<arch> daemon --addr 127.0.0.1:18477 --mirror-audio-dir ~/.cache/gemini-self-indictment`)
- **Start with live mic capture + remote workstation ASR (`flip` or `megalith`):** `./hooks/bin/stellar-fart-<os>-<arch> daemon --addr 127.0.0.1:18477 --mirror-audio-dir ~/.cache/gemini-self-indictment --mic-capture --remote-asr-host flip`
- **Enroll voice & compile FunctionGemma via Web UI:** Open http://127.0.0.1:18477
- **Compile FunctionGemma via CLI:** `./hooks/bin/stellar-fart-<os>-<arch> train --profile default`
- **Verify hash chain:** `./hooks/bin/stellar-fart-<os>-<arch> verify`
- **Export evidentiary dossier:** `./hooks/bin/stellar-fart-<os>-<arch> export-dossier --out ./dossier`
