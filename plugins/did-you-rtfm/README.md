# did-you-rtfm

![did-you-rtfm](assets/images/did-you-rtfm-banner.jpg)

> An [Agent Skill](https://agentskills.io) (with harness firewall hooks) that interrupts the agent's pivot reflex on errors during user-authorized implementation work. The moment an error, unexpected output, perceived "blocker", or plan step the code does not yet implement appears — or the agent considers substituting a tool, scoping down, applying a workaround, inserting a fallback, or declaring an item infeasible — the skill forces version verification, version-specific authoritative documentation review, assumption verification, sanity-checking against stale training-data, and minimal-repro construction before any user-facing "blocker" claim or any unauthorized plan change.

For users who want their agent to *engineer* through implementation errors instead of pivoting around them.

<!-- BEGIN: gnomatix-promo-include -->
<p>
  <a href="https://www.buymeacoffee.com/gnomatix">
    <img src="https://img.buymeacoffee.com/button-api/?text=Buy+me+a+coffee&emoji=&slug=gnomatix&button_colour=BD5FFF&font_colour=ffffff&font_family=Cookie&outline_colour=000000&coffee_colour=FFDD00" alt="Buy Me A Coffee — gnomatix">
  </a>
</p>

<!-- For JS-rendering contexts (the BMC-supplied script tag, preserved as authored):
<script type="text/javascript"
  src="https://cdnjs.buymeacoffee.com/1.0.0/button.prod.min.js"
  data-name="bmc-button"
  data-slug="gnomatix"
  data-color="#BD5FFF"
  data-emoji=""
  data-font="Cookie"
  data-text="Buy me a coffee"
  data-outline-color="#000000"
  data-font-color="#ffffff"
  data-coffee-color="#FFDD00"></script>
-->
<!-- END: gnomatix-promo-include -->

## Skills

| Skill | Role |
|---|---|
| [`did-you-rtfm`](skills/did-you-rtfm/SKILL.md) | Activates the moment the agent encounters an error or considers deviating from the agreed implementation plan. Forces version verification, version-specific authoritative documentation review, assumption verification by direct observation, sanity-checking against stale training-data, and minimal-repro construction before any user-facing "blocker" claim or any unauthorized plan change. The user — product owner, engineering lead, ultimate authority — decides all plan changes; the agent surfaces evidence and waits. |

## Hooks (`hooks.json` & JSON-stdin/stdout harness enforcement)

| Hook | Event | Role |
|---|---|---|
| [`did-you-rtfm-stop`](hooks/did-you-rtfm-stop.js) | `Stop` / `SubagentStop` | After the agent finishes a turn, scans the assistant text for high-precision pivot-language phrases. If matched, blocks the stop and routes the agent back into the `did-you-rtfm` skill discipline. |
| [`did-you-rtfm-user-reviewed-trigger-confirmation`](hooks/did-you-rtfm-user-reviewed-trigger-confirmation.js) | `PreToolUse` (Bash) | Before Bash invocation, asks the user to confirm commands that contain bypass-flag shapes (`--no-verify`, `--force`, `--skip-*`, `--allow-*`, `--ignore-*`) or TTY-faking workarounds (`script -qc`, `expect`, `echo \| sudo -S`). Routes the agent back to the skill. |

`hooks/hooks.json` loads automatically in Claude Code (and the pure-Node scripts can be wired into any CLI harness that supports JSON stdin/stdout hooks). On CLIs without Stop/PreToolUse hooks, [`skills/did-you-rtfm/SKILL.md`](skills/did-you-rtfm/SKILL.md) operates stand-alone via the cross-CLI Agent Skills standard.

## Stand-Alone & Complementary Plugins

- **Stand-alone**: Installs and operates on its own (`node` only for the optional harness hooks; zero extra tools required for the Agent Skill).
- **Complements when installed**:
  - [`staleness-guard`](../staleness-guard/): pairs error-time RTFM investigation with turn-wide live verification of environment, version, and capability claims.
  - [`critical-control-points`](../critical-control-points/): receives true post-RTFM blockers (complete with version checks and minimal-repro evidence) for structured, non-blocking user escalation.
  - [`agent-darktriad-check`](../agent-darktriad-check/): complements `did-you-rtfm`'s pivot-phrase Stop gate with KontentKop psycholinguistic evasion scoring.

## Why

The agent has a default failure mode: when implementation hits an error, it reaches reflexively for a pivot — substitute a library, propose a "workaround", declare the path infeasible, scope the feature down, insert a fallback, swallow the exception. Three failures stacked:

1. **Phantom blocker.** What looks like a tool / library / API limitation is, in the strong majority of cases, stale training-data, a misremembered flag, version conflation, a hallucinated parameter, or an unverified environment assumption. The "blocker" lives in the agent, not in the tool.
2. **Unauthorized planning authority.** The implementation plan is a contract the user authored and approved. The agent has zero authority to renegotiate it unilaterally.
3. **Compliance dressed as helpfulness.** The pivot reflex prefers *appearing productive* over *being honest about a stuck state*. Output that looks like progress while burying a deviation is dishonesty.

This skill refuses the pivot reflex. The agent stops, version-checks, RTFMs the version-specific authoritative docs (manuals, READMEs, INSTALL files, CHANGELOGs, official references — *not* forum posts), verifies its assumptions by direct observation, sanity-checks for stale training-data leakage, builds a minimal repro, and only then — if a true blocker remains — surfaces it to the user with evidence. Plan changes belong to the user.

The skill states the discipline once, as the user set it. When the documented steps conflict with anything the agent recalls from training, the discipline wins.

## What this looks like in real session data — *provisional*

Numbers below are from a partial scan of the author's own AI-coding sessions on a single machine. Transcripts on other machines have not yet been mined; treat as a directional, partial sample, not a statistically powered finding.

**Corpus:** ~356 sessions across 4 AI CLIs (Claude Code, Gemini CLI, Kiro CLI, Kiro IDE) · 9 model variants across 4 model families · ~62,900 assistant text-content lines mined.

**Pivot-language emissions detected:** ~323 (≈ 1 in every 195 assistant text lines).

**Top patterns observed (counts):**

| Pattern | Hits |
|---|---:|
| `workaround` / `work around` / `work-around` | 151 |
| `doesn't (appear to / seem to) (support / have / provide / expose)` | 40 |
| `let me try (a different / another / an alternative)` | 20 |
| `let me skip / simplify / adjust / rework` | 19 |
| `simpler / cleaner / easier (way / approach / solution)` | 15 |
| `the issue is that` | 14 |
| `let me (instead / just) try / use / create / write` | 9 |
| `falling back to` | 9 |
| `a simpler approach` | 8 |
| `rather than / instead of (using / trying)` | 8 |
| `as a workaround` | 5 |
| `(let me / I'll) (catch / wrap / swallow / silence)` | 4 |
| `let me pivot` | 2 |
| `not the right (tool / approach / library / framework)` | 1 |

**Per-(CLI, model) pivot-language emission rates:**

| CLI / Model | Lines | Hits | Rate |
|---|---:|---:|---:|
| Gemini CLI · gemini-3.1-pro-preview | 893 | 34 | 3.81% (small N) |
| Claude Code · **claude-opus-4-7** | 13,716 | 156 | **1.14%** |
| Claude Code · claude-sonnet-4-6 | 107 | 1 | 0.94% (tiny N) |
| Gemini CLI · gemini-3-flash-preview | 2,855 | 22 | 0.77% |
| Kiro CLI · claude-opus-4.5 | 130 | 1 | 0.77% (tiny N) |
| Claude Code · claude-opus-4-6 | 36,757 | 92 | 0.25% |
| Claude Code · claude-haiku-4-5 | 6,430 | 16 | 0.25% |
| Kiro CLI · auto | 1,696 | 1 | 0.06% |
| Kiro IDE · claude-opus-4.6 | 287 | 0 | 0.00% (tiny N) |
| Kiro IDE · claude-sonnet-4.6 | 36 | 0 | 0.00% (tiny N) |

The most defensible single signal in this dataset: at large sample sizes within a single user, **claude-opus-4-7 emits pivot-language at ~4.5x the rate of claude-opus-4-6**. The Gemini-pro-preview rate is the highest in the table but the corpus is much smaller, so it is indicative rather than robust.

**Correlation with directed-at-agent swearing (per-session):**

Sessions bucketed by per-session pivot-language emission count, with directed-at-agent swearing as an independent behavioral signal (no claim is made about user emotional state — that classification is prohibited per the no-emotional-inference-of-user-text rule):

| Pivot emissions in session | Sessions | Directed-at-agent swears per user-turn |
|---|---:|---:|
| 0 | 9 | 0.41% (baseline) |
| 1–2 | 6 | **1.56%** (~3.8x baseline) |
| 6+ | 1 | 3.52% (single-session, indicative) |

Sessions where the agent emits pivot-language are sessions where the user is more likely to swear at the agent — even with conservative pattern matching. This skill exists to interrupt the failure mode that drives that difference in swearing rates.

**Provisional caveats:**

- Single-machine corpus; transcripts on other machines have not yet been mined. Numbers will shift with a more complete scan.
- N = 17 main Claude Code sessions in the per-session correlation analysis. Directional, not statistically powered.
- One session in the corpus showed high directed-swear rate with **zero** detected pivot-language hits — pivot is one slice of agent failure modes, not the whole. The skill addresses that slice.
- The bare token `workaround` (top-recall hit) was confirmed in sample inspection to be predominantly *meta-discussion* of past pivots in this user's transcripts, not active pivots in progress. The hook regex therefore excludes bare `workaround` and matches only the explicit form `as a workaround` plus the higher-precision phrases below.

**Hook precision-tuned pattern set** (high-precision subset; the only patterns the Stop hook fires on):

- `doesn't (appear to / seem to) (support / have / provide / expose)`
- `falling back to` / `falls back to`
- `as a workaround`
- `let me pivot`
- `not the right (tool / approach / library / framework)`
- `(let me / I'll) (catch / wrap / swallow / silence)`

## Install

### Claude Code

From the parent marketplace repo:

```sh
/plugin marketplace add gnomatix/gnomatix-oss-skills
/plugin install did-you-rtfm@gnomatix-oss-skills
```

### Manual Claude Code install

```sh
mkdir -p ~/.claude/skills ~/.claude/hooks
cp -r plugins/did-you-rtfm/skills/* ~/.claude/skills/
cp -r plugins/did-you-rtfm/hooks/* ~/.claude/hooks/
```

Then merge the `hooks` block from [`hooks/settings.example.jsonc`](hooks/settings.example.jsonc) into `~/.claude/settings.json` or per-project `<project>/.claude/settings.local.json`.

### Other CLIs (cross-CLI Agent Skills standard)

The [`skills/`](skills/) subdirectory follows the cross-CLI [Agent Skills](https://agentskills.io) standard. Each CLI has its own install location — see the parent repo's README for per-CLI pointers. `hooks/hooks.json` registers automatically in Claude Code, while the pure-Node hook scripts accept JSON payloads on stdin for any compatible CLI harness.

## How it works

```
Implementation error encountered  ─┐
   OR                              │
Pivot under consideration ─────────┤
                                   ▼
   ┌──────────────────────────────────────┐
   │  Stop. Do not communicate the pivot. │
   └────────────────┬─────────────────────┘
                    ▼
   ┌──────────────────────────────────────┐
   │  Version-check every component       │
   └────────────────┬─────────────────────┘
                    ▼
   ┌──────────────────────────────────────┐
   │  Read version-specific authoritative │
   │  docs (manual, README, INSTALL,      │
   │  CHANGELOG, official reference,      │
   │  installed source) — not forums      │
   └────────────────┬─────────────────────┘
                    ▼
   ┌──────────────────────────────────────┐
   │  Verify input/output/environment     │
   │  assumptions by direct observation   │
   └────────────────┬─────────────────────┘
                    ▼
   ┌──────────────────────────────────────┐
   │  Sanity-check for stale or unrelated │
   │  training-data leakage               │
   └────────────────┬─────────────────────┘
                    ▼
   ┌──────────────────────────────────────┐
   │  Construct a minimal reproducible    │
   │  test                                │
   └────────────────┬─────────────────────┘
                    ▼
   ┌──────────────────────────────────────┐
   │  If a real blocker remains: surface  │
   │  with evidence; the user decides.    │
   │  Until then, the plan stands.        │
   └──────────────────────────────────────┘
```

## Layout

```
plugins/did-you-rtfm/
├── .claude-plugin/
│   └── plugin.json
├── README.md
├── skills/
│   └── did-you-rtfm/
│       └── SKILL.md
└── hooks/                                  (pure-Node harness hooks + Claude Code hooks.json)
    ├── README.md
    ├── hooks.json
    ├── settings.example.jsonc
    ├── did-you-rtfm-stop.js
    └── did-you-rtfm-user-reviewed-trigger-confirmation.js
```

## Hook audit (2026-11-23)

**Registered behavior.** [hooks/hooks.json](hooks/hooks.json) registers Stop and SubagentStop plus PreToolUse for Bash **and PowerShell**. Each invokes Node. Stop reads the entire transcript, searches backward for an assistant text array, and applies six phrase patterns. A match blocks stopping and emits instructions to ask a confirmation question, collect a false-positive record, and apply the skill. The hook itself neither calls the question tool nor writes the proposed record. It skips an already-active stop hook. Evidence: `hooks/did-you-rtfm-stop.js:19-32,42-98,100-132`.

PreToolUse strips quoted strings and heredocs, checks nine bypass/TTY pattern entries, and returns permission decision **ask**, not deny. It does not inspect prior authorization. Quoted executable content can disappear from inspection. Stop does not exclude quotations or code, accept `last_assistant_message`, or select `agent_transcript_path`; the registered SubagentStop path can therefore inspect the parent transcript rather than the completed subagent reply. Evidence: `hooks/did-you-rtfm-user-reviewed-trigger-confirmation.js:17-71,92-111`; `hooks/did-you-rtfm-stop.js:42-65`. The earlier Bash-only table and hook documentation describing denial are incomplete or inconsistent with this implementation.

**Writes, network and cost.** Both scripts use local computation; the Stop dependency is Node's filesystem API. Neither launches another process, contacts a network service, or calls a model API. Stop has transcript-size read/allocation cost plus reply scanning; PreToolUse has command-size parsing/regex cost. Node startup occurs per matching event. Blocking and permission questions can cause further model turns and human interaction; their frequency, tokens and monetary cost are unmeasured. The 10-second registration timeouts are limits, not measured costs. False-positive logging is requested of the agent and is a separate potential write.

**Default and required feature.** Plugin registration enables these automatic checks. Removing registration removes automatic phrase/bypass interception; it does not prevent the standalone documentation-investigation skill. No dedicated cross-harness installer is provided here; the settings example requires manual integration, and skill syncing does not prove hook installation on another host.

**My audit assessment.** The README supplies a provisional corpus rationale for phrase selection, but that does not establish the necessity or precision of a confirmation on every match. Lexical matches do not prove a live pivot or unauthorized command. Automatic interception depends on the hooks; the core investigation procedure does not.

**Provenance.** `fd2556cf2feb615f5e66d55bcf6b403827e8d92d` introduced the hook implementations (2026-04-28); `a54444b` added the Stop “Step 0” collection instructions; `66cbaba` changed the tool decision to ask; `14f5765` added quote stripping. These establish implementation history, not authorization. Static audit only; no live execution or benchmark was performed.

<!-- BEGIN: gnomatix-license-include -->
## License

**[Business Source License 1.1](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE)** (`BUSL-1.1`). The source is available, but this is not OSI open source.

**Commercial use is strictly prohibited without a paid commercial licensing / usage agreement with GNOMATIX.** Use by or for any government, government agency or charity is commercial use. Contact GNOMATIX first to arrange either of these:
- an ongoing support & development agreement
- a reasonable one-time usage fee, paid via [Buy Me a Coffee](https://www.buymeacoffee.com/gnomatix)

Both support continued development work on GNOMATIX projects. Contact: [`sales@gnomatix.com`](mailto:sales@gnomatix.com) or [LinkedIn](https://www.linkedin.com/company/gnomatix). General product support: [`support@gnomatix.com`](mailto:support@gnomatix.com).

The full terms, including the Additional Use Grant, the Change Date and the Change License, are in [`LICENSE`](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE).
<!-- END: gnomatix-license-include -->
