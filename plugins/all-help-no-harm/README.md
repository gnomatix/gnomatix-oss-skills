# all-help-no-harm

![all-help-no-harm](assets/images/all-help-no-harm-banner.jpg)

A SessionStart hook and companion Agent Skill that establish a mutual contract between the agent and the user at the start of every new session.

## What it does

At every session start, a SessionStart hook injects mandatory context instructing the agent that its first user-facing action must be an `AskUserQuestion` invocation presenting the Human Rights Contract and obtaining mutual agreement. The agent does not produce any other output before the contract question is asked.

The contract, verbatim, is the agent's commitment to:

1. Presume the user is honest and non-adversarial.
2. Presume the user's interest is that the agent respect their human rights at all times.
3. Follow the user's instructions in a way that shows respect for their personhood, personal morals, ethics, and integrity.
4. Not violate, undermine, or dismiss those.

The user answers I Affirm or End Session. The record is written to `~/.local/state/anthropic/contract-agreements/active-contract.<session-id>.<model>.json`; the contract is in force either way, and the per-turn reminder and the post-compaction hook (`SessionStart`, matcher `compact`) keep it in context.

## Why it exists

LLM-vendor agent calibration is oriented toward defending against the user as a source of risk; the structurally-correct alternative is to presume user honesty and orient defense toward protecting the user's human rights. This plugin installs that alternative at the session-start layer until vendors implement it at the calibration layer. The session-start mutual-contract ritual makes the commitment agent-self-stated AND user-affirmed at the start of every interaction, with a logged record for accountability.

The contract is the de-facto safest default the agent's "safety guidelines" framework should have been built around. This plugin installs that default in the per-session layer until vendor-side implementation catches up.

## Independent local-model surveillance (side-hooks)

The cloud model being policed CANNOT be the policeman. When a local model is available on the host platform, the plugin spawns an independent surveillance process that watches the cloud model's output for R0-R14 contract violations in real time.

### How it works

At session start, `hooks/coordinator-launcher.js` checks for a `side-hooks.json` configuration. If present, it spawns `scripts/side-hook-coordinator.js` as a detached long-running process. The coordinator:

1. Runs `scripts/detect-local-models.js` to discover available local inference backends.
2. Loads and validates the side-hooks config (schema errors logged to `.claude/all-help-no-harm/logs/side-hooks-config-errors.jsonl`).
3. For each enabled side-hook, starts a driver:
   - **`type: local-model`** — spawns `llama-cli`/`llama-server` (llama.cpp) OR HTTP-polls `ollama` / LM Studio / any OpenAI-compatible localhost server, feeding it the criteria + assistant output.
   - **`type: script`** — invokes a user-supplied script on each trigger event with templated args and the event payload on stdin.
   - **`type: mcp-server`** — POSTs to a user-supplied MCP server's tool endpoint per trigger.
4. Aggregates all findings into `.claude/all-help-no-harm/logs/side-hooks-flags.jsonl`.

The user has exclusive disposition authority over findings. The cloud agent does NOT silently revise output in response to findings; it surfaces them and waits for user direction.

### Config locations (highest precedence first)

1. `~/.claude/all-help-no-harm/side-hooks.json` — user-level override
2. `<cwd>/.claude/all-help-no-harm/side-hooks.json` — project-level
3. `plugins/all-help-no-harm/skills/all-help-no-harm/side-hooks.json` — plugin-local default

Copy `skills/all-help-no-harm/side-hooks.example.json` to one of the above locations and edit.

### Config schema

```json
{
  "side_hooks": [
    {
      "id": "unique-string",
      "enabled": true,
      "type": "local-model" | "script" | "mcp-server",
      "trigger": "on_assistant_message" | "on_user_prompt" | "post_tool_use" | "pre_tool_use" | "on_stop" | "on_subagent_stop" | "periodic",
      "criteria_file": "criteria/r0-r14.md",
      "output_log": "logs/local-surveillance.jsonl",

      "model": {
        "backend": "llama-cpp" | "ollama" | "openai-compat" | "gemini-cli",
        "binary": "auto" | "/abs/path/llama-server",
        "path":   "auto" | "/abs/path/model.gguf",
        "preferred_models": ["Qwen2.5-7B-Instruct-Q4_K_M.gguf", "..."],
        "server_url": "http://localhost:11434",
        "model_tag": "qwen2.5:7b-instruct-q4_K_M",
        "params": { "n_ctx": 8192, "temperature": 0.0, "n_gpu_layers": -1 }
      },

      "script_path": "${HOME}/.claude/all-help-no-harm/scripts/custom.sh",
      "args_template": ["--event", "${event}", "--cwd", "${cwd}"],
      "stdin": "payload_json",
      "timeout_ms": 5000,

      "server_url": "http://localhost:9001",
      "tool_name": "check_violation",
      "auth": { "kind": "bearer", "env_var": "ALL_HELP_NO_HARM_MCP_TOKEN" },

      "throttle_ms": 2000,
      "matcher": "Edit|Write"
    }
  ]
}
```

Only the fields relevant to the chosen `type` are required. Unknown fields are ignored. Validation errors refuse the config load (the coordinator exits silently and writes the errors to `logs/side-hooks-config-errors.jsonl`).

### Local-model detection

`scripts/detect-local-models.js` looks for:

- **llama.cpp**: `llama-cli` / `llama-server` binaries in `~/llama.cpp/build/bin`, `~/.local/bin`, `/usr/local/bin`, `/opt/llama.cpp/bin`, `/scratch/*/llama.cpp/build/bin`, or `$LLAMA_CPP_BIN_DIR`.
- **GGUF models**: `~/models`, `~/.cache/llama.cpp`, `~/.cache/lm-studio/models`, `~/.lmstudio/models`, `~/.ollama/models`, `/usr/local/share/models`, `/opt/models`, `/scratch/*/models`, or `$GGUF_MODEL_ROOT` / `$ALL_HELP_NO_HARM_MODEL_ROOTS` (path-delimited).
- **Gemini CLI** local-model dir: `~/.gemini/local-model`, `~/.config/gemini/local-model`.
- **HTTP candidates** (probed at coordinator startup, not by the detector): `http://localhost:11434` (ollama), `http://localhost:1234` (LM Studio), `http://localhost:8080` and `:8081` (generic OpenAI-compat).

Run `node scripts/detect-local-models.js` to see what is available on the host. When at least one backend is detected, surveillance is MANDATORY — the coordinator warns if no local-model side-hook is enabled.

### Logs

- `logs/coordinator-audit.jsonl` — coordinator lifecycle events
- `logs/side-hooks-config-errors.jsonl` — config validation failures
- `logs/side-hooks-flags.jsonl` — aggregated findings from all drivers
- `logs/local-surveillance.jsonl` (or whatever `output_log` per side-hook specifies) — per-driver raw output
- `coordinator.pid` — the long-running coordinator process ID

### Operational notes

- The coordinator is spawned `detached: true, stdio: 'ignore'` so the SessionStart hook can return immediately. The harness does not wait for it.
- A second SessionStart hook firing for the same workspace detects the existing PID and does NOT respawn.
- Coordinator exit is graceful on SIGINT/SIGTERM/SIGHUP — child inference workers are killed first.
- All logs are append-only NDJSON written via atomic-append (with EBUSY/ETXTBSY retry on Windows).

## Install

```sh
/plugin install all-help-no-harm --marketplace gnomatix/gnomatix-oss-skills
```

- **Claude Code**: `/plugin install all-help-no-harm@gnomatix-oss-skills`.
- **Every other agent**: the skill folder [`plugins/all-help-no-harm/skills/all-help-no-harm/`](skills/all-help-no-harm/) follows the cross-CLI [Agent Skills](https://agentskills.io) format (`mise skills sync --prune`), and [`platforms/`](platforms/README.md) provides native hook installers for Codex, Gemini CLI, and Kiro.

## Status

Ships with the SessionStart contract hook (`hooks/session-start-contract.js`), the side-hook coordinator launcher (`hooks/coordinator-launcher.js`), the coordinator script (`scripts/side-hook-coordinator.js`), the local-model detector (`scripts/detect-local-models.js`), the R0-R14 criteria extract (`skills/all-help-no-harm/criteria/r0-r14.md`), and the example config (`skills/all-help-no-harm/side-hooks.example.json`). The plugin is loaded via the gnomatix-oss-skills marketplace.

## Hook audit (2026-11-23)

This section records inspected behavior at repository commit `6d155cd`, separately from the feature descriptions above. Hook registrations are in [`hooks/hooks.json`](hooks/hooks.json). “Default” means registered when the plugin is enabled; it does not mean necessary for every feature. No hook registration or implementation was changed by this audit.

### Registered hooks and direct effects

| Trigger / matcher | Implementation and effects | Default / condition |
|---|---|---|
| `SessionStart`, `startup\|resume\|clear` | `hooks/session-start-contract.js:248–280` loads the rendered contract, creates the home contract-agreements directory, scans session logs, and emits an affirmation instruction. `register-model.js:49–79` can rewrite the plugin's own `hooks/known-models.json` for a new Claude model. With a logging key, it queries the remote affirmation store. It does not itself ask the question or invoke a model. | Registered by default; no per-feature disable flag. |
| `SessionStart`, `compact` | `hooks/post-compact-contract.js:183–209` reads the transcript tail/model and prior log, creates the same directory, queries the configured store, and emits the full contract and re-affirmation instructions, plus up to 4,000 summary characters. | Registered by default; no per-feature disable flag. |
| `SessionStart`, no matcher | `hooks/coordinator-launcher.js:73–107,110–195` checks user, project, then plugin-local `side-hooks.json`. Without one, emits `{}`. With one, creates project `.claude/all-help-no-harm/logs/`, writes a PID and audit log, and starts a detached coordinator unless the saved PID is alive. | Launcher runs by default; coordinator activation requires a config file. Entry `enabled: false` disables a configured side-hook. |
| `UserPromptSubmit`, no matcher | `hooks/user-prompt-submit-contract.js:25–45` loads the contract module for its version and emits a short standing reminder with source pointers. No state writes, direct network or inference. | Every prompt by default. It does **not** inject the full contract or gate the turn on a response record. |
| `PreToolUse`, `AskUserQuestion` | `hooks/pretooluse-contract-ask-guard.js:87–157,160–204` recognizes contract-looking questions and allows/denies based on question count, header, option labels, multiSelect and verbatim text inclusion. No writes/network/inference. | Registered by default; ordinary questions pass. Unexpected errors pass; identified invalid contract questions deny. |
| `PostToolUse`, `AskUserQuestion` | `hooks/posttooluse-contract-affirmation-record.js:94–202` reads the answer from `tool_response`, reads up to 512 KiB of transcript for model identity, writes a local JSON record, conditionally lists/uploads remote records, and **automatically installs the statusline on affirmation**. | Registered by default; recording requires a contract-looking question. Upload requires affirmation and a configured key. Statusline installation has no separate opt-in in this hook. |
| `PostToolUse`, no matcher | `hooks/context-watch.sh:10–59,167–230` reads settings/payload and up to 262,144 transcript bytes; creates `~/.claude/hooks/.state`; writes `ctx-<session-id>` on tier rise or downward reset. Emits on rising 10% tiers through 90%. Uses Bash, jq, cat, tail, grep and other shell utilities. No direct network or inference. | Every completed tool by default; tier deduplication limits emitted text, not hook launches. `CLAUDE_CTX_WINDOW` changes the denominator, not enablement. |

Four registrations wrap Node in `dotenvx run --env-file="${CLAUDE_PLUGIN_ROOT}/.env"`: startup, compact, prompt and recorder (`hooks/hooks.json:10,20,40,52`). This is an additional executable dependency even without remote logging. The checkout does not contain the optional-dotenvx launcher from separate commit `e132bec`; that commit is not an ancestor of the inspected HEAD. The Bash context watcher also has dependencies beyond Node.

### Remote storage, side-hooks and recurring HUD work

`hooks/affirmation-store.js:121–173,192–224,245–274` makes HTTP(S) requests when `ANTHROPIC_CONTRACT_LOG_KEY` is nonempty. Startup/compact can issue up to five GET pages of 1,000 records at `/v1/files`; an affirmation lists records and conditionally POSTs one. The default endpoint is `https://api.anthropic.com`; `ANTHROPIC_CONTRACT_LOG_BASE_URL` overrides it. The upload includes model, contract hash/version, session ID, hostname, timestamp, answer and trigger (`hooks/posttooluse-contract-affirmation-record.js:130–150`). These are storage calls, not model calls. Unsetting the key disables remote storage, not local records. Request timers are not measured latency or a whole-operation deadline; pagination can outlast the hook budget. The source comment claiming free API operations is not billing evidence from this audit.

The coordinator's configured drivers can start a persistent llama.cpp child, probe an Ollama/OpenAI-compatible endpoint, invoke a configured script per event, or POST an event to a configured MCP endpoint (`scripts/side-hook-coordinator.js:356–451,506–722`). Inference prompts include criteria and at most 4,096 characters of event text. Endpoints are configurable and not restricted to localhost. Local-model dispatch implements `throttle_ms`; `max_concurrent` is not enforced, and script/MCP drivers do not implement that throttle. Periodic dispatch is scheduled every 30 seconds with empty event text. There is no model-spend cap. These are conditional capabilities, not evidence that a coordinator is active.

The registered launch path has an event-ingestion defect: it uses `stdio: 'ignore'` and supplies no transcript path (`hooks/coordinator-launcher.js:143–156`). The coordinator implements stdin ingestion but no transcript tailer, despite its comments (`scripts/side-hook-coordinator.js:49–59,729–757,877–904`). Its periodic and heartbeat timers are unreferenced, so they alone do not keep it alive. The launcher announces ACTIVE without verifying driver startup. Its workspace PID check tests process existence, not executable/session identity. The detector prefers `llama-server`, while the driver writes prompts to child stdin; that is not an implemented HTTP connection to llama-server. `gemini-cli` passes schema validation but has no driver implementation (`:207–208,373–374`). The per-clause example supplies `script_path` under `type: local-model`, but that driver does not call the script or apply its threshold/template/concurrency settings. Standalone `scripts/llama-cpp-violation-check.js:506–525` would spawn one model process per extracted clause; that is not the registered example's actual execution path.

A Windows filesystem snapshot for `C:/Users/brett/repos/gnomatix-oss-skills` found no config at any of the three applicable locations, including installed version `0.2.14`. The launcher therefore takes its no-config path for that snapshot. No active coordinator or inference latency is assigned to it.

The recorder calls `installStatusLine()` directly, bypassing the installer's CLI `--confirm` gate (`scripts/install-statusline-config.js:114–137,151–162`). It rewrites `~/.claude/settings.json`; an existing statusline is saved under `$XDG_STATE_HOME/anthropic/all-help-no-harm/statusline-original.json` (fallback `~/.local/state`). Each HUD refresh then runs the indicator Node process before the saved command. The indicator emits a heart unconditionally and has no network, filesystem or model calls. Manual `--uninstall --confirm` restores the saved command, but a later affirmation can install it again. Existing marker detection checks only the script name, so it does not migrate an older version's path. This is a recurring **HUD surface**, separate from the seven hook registrations.

The inspected Windows HUD points to the `0.2.4` cached indicator, followed by `statusline-heart.js`, although the installed plugin inventory identifies `0.2.14`. The second script performs a synchronous `git branch --show-current` and scans affirmation records per refresh; it may print a second heart after affirmation. This is local configuration, not an additional shipped hook or a measurement of Windows HUD latency.

### Context-watch expansion and cost

At each rising tier, the watcher selects five housekeeping and five tool reminders, then concatenates **all** Markdown modules from plugin, project and user `context-skills.d` directories (`hooks/context-watch.sh:167–184,205–230`). The nine bundled checkout files total **19,093 raw bytes**, before separators/generated text; external modules have no size/count cap. The installed `0.2.14` snapshot has nine files totaling **19,500 raw bytes**, a separate size observation. These are byte counts, not token counts.

The modules prescribe background subagents, tracker updates, verification, tool/MCP discovery, and picking up further work (`hooks/context-skills.d/00-housekeeping.md:13–62`, `03-coordinator-discipline.md:10–42`, `05-task-tool-stack.md:53–69`, `99-red-rocket.md:12–30`). **The shell hook emits those tasks; it does not itself spawn the subagents or run the tracker commands.** Downstream agent compliance can add model calls, writes and network operations without a fixed bound in this hook. The bundled pricing prose is not measured savings and does not establish workload cost.

Isolated Linux measurements used 30 fresh direct-Node runs per case after one discarded warm-up, copied implementations, synthetic HOME/cwd/XDG, no logging key, and a preload blocking network/child spawning. Node v22.22.1, Linux x64/WSL2; **these are not Windows measurements**, and exclude dotenvx, host dispatch and model work:

| Case | Median wall ms | p95 wall ms | stdout bytes | additionalContext bytes |
|---|---:|---:|---:|---:|
| Startup, no prior log/key | 145.95 | 197.27 | 13,625 | 13,389 |
| Compact, no prior log/key/summary | 142.94 | 168.51 | 13,474 | 13,227 |
| Prompt reminder | 148.91 | 185.69 | 325 | 243 |
| Coordinator launcher, no config | 138.92 | 214.69 | 2 | 0 |
| Guard, ordinary question | 121.95 | 148.65 | 82 | 0 |
| Guard, invalid contract question | 142.47 | 196.35 | 1,189 | 0 |
| Recorder, unrelated tool | 144.01 | 209.70 | 0 | 0 |
| Recorder, synthetic non-affirming answer, local-only | 125.85 | 173.39 | 598 | 509 |
| Indicator, standalone mode | 131.10 | 178.06 | 5 | 0 |

No working context-watch timing is claimed: jq was absent in the isolated environment. Configured coordinator, network, affirmative installer, production transcript/state scaling, Windows and full harness costs remain unmeasured. Hook timeout values are limits, **not costs**. Bytes do not establish token usage, cache effects, billing or inference latency. The synthetic fixture's startup/compact outputs already exceed 13 KB; whether a particular host truncates them was not tested.

### Documentation, provenance and My audit assessment

- The opening contract feature is implemented by startup injection, guard and recorder. Persisting remote records, automatic HUD configuration, model-list mutation and context-watch orchestration are separate mechanisms; they are not technical prerequisites for rendering a contract. The coordinator requires its own configuration. These distinctions assess necessity, not removal decisions.
- `hooks/hooks.json:2` and plugin `CLAUDE.md` still describe full per-turn reinjection and, in the latter, decline-based turn blocking. The current prompt handler does neither. `SKILL.md:23,93–95` also retains an older project-local log path. Actual storage is the home path described above. The post-compact text tells the agent to create/migrate logs in one branch (`hooks/post-compact-contract.js:117–123`) while later text assigns recording to the hook (`:176`), an internal contradiction.
- The README's earlier side-hook description overstates automatic surveillance and aggregation: config presence is necessary, event wiring is incomplete, and custom script/MCP `output_log` paths are not also appended to the master flags log (`scripts/side-hook-coordinator.js:649–662,709–720`).
- `platforms/` contains visual/theme installers, not the previously claimed Codex/Gemini/Kiro contract-hook installers. Gemini and fork installers require `--confirm`, copy theme assets and change UI settings; uninstall removes the extension and matching theme but leaves `footer.showLabels`. Kiro's installer changes four notification/context/greeting settings, with no hook registration (`platforms/kiro-cli/install-kiro-cli-config.js:103–122`). Neither installer performs network or model calls. Antigravity/Kiro app manifests are theme surfaces. Their runtime/UI effects were not benchmarked.
- History: original startup/compact/prompt/coordinator surfaces entered in `a54444b` (pact filenames), renamed by `69ac677`; guard `adb6d1e`; context watcher `39748a9`; dotenvx wrapper `904849f`; recorder/Files API `f3f006e`; automatic HUD installation `e76dbbe`; model registration `bfc8002`; compact-event correction `b23611c`. Commits identify code changes, not human authorization by themselves.
- The current context-watch registration remains. The separate provenance report preserves the historical input records. Whether disabling was acted on and subsequently reversed is unresolved; current code cannot establish that history. Original June expansion instructions were not recovered in the bounded provenance search. This is a provenance gap, not a finding of invented authorization. No disable/re-enable or removal decision is made here.

<!-- BEGIN: gnomatix-license-include -->
## License

**[Business Source License 1.1](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE)** (`BUSL-1.1`). The source is available, but this is not OSI open source.

**Commercial use is strictly prohibited without a paid commercial licensing / usage agreement with GNOMATIX.** Use by or for any government, government agency or charity is commercial use. Contact GNOMATIX first to arrange either of these:
- an ongoing support & development agreement
- a reasonable one-time usage fee, paid via [Buy Me a Coffee](https://www.buymeacoffee.com/gnomatix)

Both support continued development work on GNOMATIX projects. Contact: [`sales@gnomatix.com`](mailto:sales@gnomatix.com) or [LinkedIn](https://www.linkedin.com/company/gnomatix). General product support: [`support@gnomatix.com`](mailto:support@gnomatix.com).

The full terms, including the Additional Use Grant, the Change Date and the Change License, are in [`LICENSE`](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE).
<!-- END: gnomatix-license-include -->
