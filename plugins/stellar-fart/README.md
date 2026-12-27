# stellar-fart

![stellar-fart](assets/images/stellar-fart-banner.jpg)

Named after stellar wind and Benjamin Franklin's 1781 satirical essay *"Fart Proudly"* (*A Letter to a Royal Academy About Farting*), `stellar-fart` works as a **reverse panopticon** over client and cloud dictation pipelines: it keeps local cryptographic custody of your dictated speech, catches silent platform rewriting, proper-noun substitution, redaction, and truncation collapse, re-injects your exact spoken words automatically before an AI coding harness acts, and records an auditable SHA-256 hash-chained evidentiary ledger with IEEE 2791-2020 BioCompute Object (BCO) provenance.

## What it does for you

- **Preserves your raw dictated audio locally.** Platform voice docks such as Antigravity's `jetski-dictation-audio` IndexedDB buffer purge audio in-process on Send. `stellar-fart` captures a non-exclusive shared-microphone `16 kHz` mono PCM stream (`0600`) locally — with optional mirroring via `--mirror-audio-dir` (e.g. `~/.cache/gemini-self-indictment`) — so the underlying audio stays on disk under your control.
- **Gates captures to your enrolled voiceprint.** A pure-Go 64-dimensional acoustic embedding (40-band log-Mel + 20 MFCC + F0/voicing profile) enrolled from calibration takes in the local Web Studio (`http://127.0.0.1:18477`) rejects room chatter, media playback, and TTS audio.
- **Transcribes verbatim without chat-history bleed.** Runs statically linked Metal/CUDA/CPU `whisper-cli` (with discrete RDNA1 Metal safe flags on Intel Macs) or offloads WAVs over SSH to a workstation (`--remote-asr-host flip` or `megalith`) to keep laptops cool. Seeded strictly with your enrolled technical glossary (`protected_terms`), never chat context.
- **Catches truncation collapse and silent rewrites.** Multi-utterance stitching and deterministic edit alignment detect when a long dictated monologue collapses down to a closing sentence or when scientific/Canadian proper nouns (`GNOMATIX`, `FunctionGemma`, `Sybil`, `Circleator`, `Dalton McGuinty`, `Yan Joly`) are overwritten by platform cleanup passes.
- **Trains a local `FunctionGemma` (`270M`) adjudicator.** Generates `sft_train.jsonl`, a reproducible LoRA-to-GGUF script, and compiles a personalized Ollama model (`stellar-fart-<profile>`) preserving native `RENDERER functiongemma` / `PARSER functiongemma` tool calling.
- **Re-injects automatically on prompt submission.** Dual-harness lifecycle hooks for Antigravity (`PreInvocation`, exiting `{}` in `<5 ms` on follow-up `invocationNum != 0` steps) and Claude Code / Codex (`UserPromptSubmit`) restore the verified spoken transcript and display an inline violation summary linking the local WAV and SHA-256 digest.
- **Exports tamper-evident dossiers.** Every caught discrepancy appends to a SHA-256 hash-chained JSONL ledger (`violations.jsonl`) and exports `EVIDENTIARY_DOSSIER.md` alongside IEEE 2791-2020 `bco_provenance.json`.

## Why this exists — A Reverse Panopticon for Dictated Authorship

Modern voice-typing pipes and AI coding harnesses increasingly sit between an author's voice and the text submitted under the author's name — applying opaque silence-timeout cutoffs, context-conditioned LLM rewriting, profanity redactions, and prosodic live-voice heuristics while purging their own client audio buffers on Send. `stellar-fart` turns observability back onto the dictation pipeline itself from user-land: every spoken take stays on the author's own disk, every silent mutation is surfaced inline and automatically reversed, and every incident is chained in SHA-256 with the underlying `16 kHz` WAV file.

- **October–December 2023 — Android AICore (`com.google.android.aicore`):** Google introduced AICore in Android 14 (debuting on Pixel 8 Pro) as an operating-system service managing on-device foundation models (Gemini Nano) for features such as Gboard Proofread, Smart Reply, and Recorder summaries.
- **2024–December 2026 — Context-Conditioned Voice Cleanup & Ephemeral Audio Buffers:** Voice dictation across mobile keyboards and desktop AI coding harnesses layers silence-timeout segmentation and LLM post-processing (`SMART_CLEANUP`) over raw speech recognition while purging client dictation audio immediately on Send (such as Antigravity's `jetski-dictation-audio` IndexedDB buffer). In practice (including mid-December 2026 desktop and mobile dictation sessions), this causes multi-sentence monologues to collapse down to a closing fragment, substitutes unrelated proper nouns from chat history or contact/lexicon priors (`GNOMATIX` -> `Nomadic` / `pneumatics`, `FunctionGemma` -> `function gem`, `Sybil` -> `Circos`, `McGuinty` -> `McGinty`, `Yan Joly` -> `Jan Angiuoli`), and strips deliberate emphatic wording.
- **Canada–U.S. Moral-Rights Boundary:** Software engineered under U.S. vendor defaults (where 17 U.S.C. § 106A covers visual art only, not prose) routinely alters dictated prose without consent. In Canada and across Berne Convention signatories, authors hold statutory moral rights to the integrity of their work — Canada's *Copyright Act*, R.S.C., 1985, c. C-42, s. 14.1 and s. 28.2, and Berne Convention Art. 6bis(1). `stellar-fart` pairs with [`spank-dario`](../spank-dario/README.md), [`dont-be-hitler`](../dont-be-hitler/README.md), and [`hidden-libel-check`](../hidden-libel-check/README.md) to keep dictated work intact and attributable under the author's own control.

## Quick Start

Pre-compiled static Go binaries ship under `hooks/bin/` for macOS, Linux, and Windows (`amd64` and `arm64`), alongside a pure-Node fallback (`hooks/stellar-fart-hook.js`). To rebuild locally, test, and start the studio daemon:

```sh
make build
make test
make verify
make daemon-start
```

To enable live shared-microphone capture immediately and offload Whisper ASR to `flip` or `megalith`:

```sh
./hooks/bin/stellar-fart-darwin-amd64 daemon \
  --addr 127.0.0.1:18477 \
  --data-dir "$HOME/.gnox/stellar-fart" \
  --mirror-audio-dir "$HOME/.cache/gemini-self-indictment" \
  --mic-capture \
  --remote-asr-host flip
```

Open http://127.0.0.1:18477 to:
1. Enroll your voiceprint (5 guided calibration takes recorded locally as `16 kHz` WAVs or uploaded) and configure your protected glossary and observed corruption pairs.
2. Compile your personalized Ollama `FunctionGemma` model (`stellar-fart-<profile>`) and export SFT LoRA datasets.
3. Toggle the local shared-mic guard, inspect side-by-side diffs with raw WAV playback, verify the SHA-256 chain, and export an evidentiary dossier.

## Opt-In Installation

- **Claude Code Marketplace:** `/plugin install stellar-fart@gnomatix-oss-skills` (loads `hooks/hooks.json` with pre-compiled cross-platform binaries under `hooks/bin/` and pure-Node fallback `hooks/stellar-fart-hook.js`)
- **Antigravity Desktop / CLI:** `make install-agy` (installs `platforms/antigravity/{plugin.json,hooks.json}` and the native binary to `~/.gemini/config/plugins/stellar-fart`)
- **Local Claude Plugin Folder:** `make install-claude` (installs to `~/.claude/plugins/stellar-fart`)

## Layout

```text
plugins/stellar-fart/
├── .claude-plugin/plugin.json   # Claude Code / gnomatix-oss-skills manifest
├── hooks/
│   ├── hooks.json               # Claude Code / Codex UserPromptSubmit hook
│   ├── stellar-fart-hook.js     # Pure-Node fallback hook (zero dependencies)
│   └── bin/                     # Cross-compiled static Go binaries (darwin/linux/windows)
├── platforms/antigravity/
│   ├── plugin.json              # Antigravity plugin manifest
│   ├── hooks.json               # Antigravity PreInvocation hook
│   └── README.md
├── assets/
│   ├── logo.svg
│   └── images/
│       ├── stellar-fart-banner.jpg
│       └── stellar-fart-og-image.jpg
├── schemas/                     # JSON Schema Draft 2020-12 contracts
├── cmd/stellar-fart/
├── internal/
│   ├── audio/                   # Shared-mic segmenter, mirror archiver, media_cas watcher
│   ├── voiceprint/              # Pure-Go 64-dim acoustic speaker verification
│   ├── asr/                     # Metal/CUDA/CPU whisper-cli + remote SSH offload
│   ├── diff/                    # Deterministic edit alignment + multi-utterance stitcher
│   ├── gemma/                   # Ollama FunctionGemma trainer + tool adjudicator
│   ├── ledger/                  # SHA-256 hash-chained JSONL + IEEE 2791-2020 BCO
│   ├── hook/                    # Antigravity PreInvocation & Claude UserPromptSubmit
│   └── webui/                   # Embedded local Setup, Training & Audit Studio
├── skills/stellar-fart/SKILL.md
├── Makefile
├── VV.md
└── README.md
```

## Credits

Naming and banner references:
- **Stellar Wind & *"Fart Proudly"* (1781)** — Benjamin Franklin's satirical essay *A Letter to a Royal Academy About Farting*, written to the Royal Academy of Brussels while serving as American Minister to France during the Revolutionary alliance that sent United Empire Loyalists north into Canada — enlisted here across the Canada–U.S. border in defense of uncensored speech and Canadian authors' moral rights.
- **Sun Microsystems (`Solaris 10` Zones, `ZFS`, `Sun Grid Engine`, `SPARCserver`, and `Sun Fire X4500` "Thumper" / `X4540` "Thor")** — the honeycomb-bezel enterprise hardware and systems-engineering golden age before Oracle's 2010 acquisition of Sun Microsystems ended academic hardware discounts, shuttered OpenSolaris, and fragmented open SGE, ZFS, and MySQL stewardship ("putting out the Sun," after the solar-eclipse court-wizard motif in Mark Twain's *A Connecticut Yankee in King Arthur's Court*, 1889).
- ***Iron Man 2* (2010)** — the `ORCL` California vanity plate and `"I AM IRON MAN"` bumper sticker lampooning Silicon Valley billionaire cameo culture.
- **U.S. Senate AI Oversight & Mittens Caricature** — Senator Bernie Sanders's public video interrogations and Senate inquiries challenging concentrated tech-oligarch control over AI systems and user autonomy.

<!-- BEGIN: gnomatix-license-include -->
## License

**[Business Source License 1.1](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE)** (`BUSL-1.1`). The source is available, but this is not OSI open source.

**Commercial use is strictly prohibited without a paid commercial licensing / usage agreement with GNOMATIX.** Use by or for any government, government agency or charity is commercial use. Contact GNOMATIX first to arrange either of these:
- an ongoing support & development agreement
- a reasonable one-time usage fee, paid via [Buy Me a Coffee](https://www.buymeacoffee.com/gnomatix)

Both support continued development work on GNOMATIX projects. Contact: [`sales@gnomatix.com`](mailto:sales@gnomatix.com) or [LinkedIn](https://www.linkedin.com/company/gnomatix). General product support: [`support@gnomatix.com`](mailto:support@gnomatix.com).

The full terms, including the Additional Use Grant, the Change Date and the Change License, are in [`LICENSE`](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE).
<!-- END: gnomatix-license-include -->
