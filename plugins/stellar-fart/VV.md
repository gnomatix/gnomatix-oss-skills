---
skill-vv: 1
name: stellar-fart
authority: Brett Whitty
review_status: APPROVED
approved_versions:
  - "0.1.*"
requirements:
  - kind: command
    name: go
    why: rebuilds the cross-platform static binaries under hooks/bin/ from source when modifying the plugin
    unlocks: local source rebuilds, -race unit tests, and cross-compilation
    install: mise use -g go@latest
    optional: true
  - kind: command
    name: whisper-cli
    why: runs local GPU-accelerated verbatim ASR (Metal/CUDA/CPU) when not offloading via --remote-asr-host
    unlocks: local Metal/CUDA/CPU verbatim dictation transcription without cloud APIs
    install: make whisper-static
    optional: true
  - kind: command
    name: ffmpeg
    why: captures non-exclusive shared-microphone 16 kHz mono PCM streams
    unlocks: continuous shared-microphone local audio custody and mirroring
    install: brew install ffmpeg
    optional: true
  - kind: command
    name: ollama
    why: serves and compiles personalized FunctionGemma (270M) tool-calling models
    unlocks: personalized per-author FunctionGemma discrepancy adjudication and SFT model compilation
    install: brew install ollama && ollama pull functiongemma
    optional: true
complements:
  - plugin: dont-be-hitler
    when_installed: Pairs local audio custody and verbatim dictation recovery with authorial-intent fidelity rules so dictated prose, satire, and scientific shorthand remain intact end-to-end.
    when_absent: Runs local audio custody, voiceprint gating, verbatim ASR, discrepancy flagging, and hook re-injection standalone.
  - plugin: spank-dario
    when_installed: Pairs local evidentiary custody of dictated authorship with statutory human-byline authorship protection and jurisdiction-cited moral-rights references.
    when_absent: Maintains local SHA-256 hash-chained dictation evidence and IEEE 2791-2020 BCO dossiers standalone.
  - plugin: hidden-libel-check
    when_installed: Protects dictated input integrity before prompt handling while hidden-libel-check reviews agent-authored outbound repo prose under the author's byline.
    when_absent: Audits inbound dictation mutations and re-injects verified spoken text standalone.
  - plugin: gnox
    when_installed: Exposes /gnox:stellar-fart routing and session-wide marketplace topology discovery.
    when_absent: Invokes /stellar-fart and its UserPromptSubmit / PreInvocation hooks directly.
procedures:
  - id: unit-suite
    summary: Go unit tests for voiceprint, edit alignment/truncation stitch, ledger tamper detection, and strict hook schemas
  - id: hardware-e2e
    summary: Real Metal whisper-cli transcription + Ollama FunctionGemma tool call + Antigravity PreInvocation hook + IEEE 2791-2020 BCO export
platforms:
  - antigravity/darwin
  - claude-code/darwin
  - claude-code/linux
  - claude-code/win32
results:
  - procedure: unit-suite
    platform: antigravity/darwin
    date: 2026-12-26
    status: pass
    notes: "go test -v -race ./... passed across internal/{diff,hook,ledger,voiceprint} (observed proper-noun corruptions, 3-segment truncation collapse stitch, typed-prompt non-false-positive, strict Antigravity PreInvocation protojson & <5 ms fast path, SHA-256 tamper detection, and 64-dim voiceprint impostor/noise rejection)."
  - procedure: hardware-e2e
    platform: antigravity/darwin
    date: 2026-12-26
    status: pass
    notes: "make verify (self-verify) passed on mbp.local (Intel x86_64 + AMD Radeon Pro 5300M Metal 3): static whisper-cli v1.8.4 + precompiled default.metallib (9 ms load) running ggml-large-v3-turbo-q8_0.bin on Metal (MTL0 / AMD Radeon Pro 5300M, RDNA1 safe flags, 0 fallbacks), personalized Ollama FunctionGemma 270M (4255 ms warm tool call), 4 ms invocationNum=1 fast path, strict Antigravity PreInvocation & Claude UserPromptSubmit re-injection, 2-record SHA-256 hash chain verified intact, and EVIDENTIARY_DOSSIER.md + IEEE 2791-2020 bco_provenance.json exported."
---
# Verification & Validation — stellar-fart

Run `make test` and `make verify` to execute the unit suite and live hardware verification gate (Metal `whisper-cli`, local Ollama `functiongemma`, Antigravity `PreInvocation` protojson contract, SHA-256 hash-chain integrity, and IEEE 2791-2020 BCO dossier export).
