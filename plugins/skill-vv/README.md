# skill-vv

![skill-vv](assets/images/skill-vv-banner.jpg)

Verification, requirement readiness, and complementary topology status for skills, across vendors.

Before a skill's first real use in a session, `skill-vv` does two things, in this order:

1. It surfaces the skill's requirements (commands, environment variables, node modules, or files — distinguishing required baseline items from `optional: true` local tools and what extended capabilities each optional tool `unlocks`), and offers to install or configure anything missing.
2. It checks whether the current model and platform have passed the skill's V&V procedures, and offers to run them if not.

Results are recorded. A failure is fixed on the spot, or explained to you directly with the evidence and what blocks the fix. `skill-vv status <skill>` also resolves any `complements:` entries declared in a plugin's `VV.md`, reporting whether each companion plugin is active (`dovetailed`) or absent (`standalone`).

## How it works

- **`VV.md`**, beside each skill, holds the state as YAML frontmatter: requirements (`optional: false` and `optional: true` + `unlocks`), complementary marketplace plugins (`complements`), procedures, claimed platforms, and verified results. The schema is in [`skills/skill-vv/references/vv-schema.md`](skills/skill-vv/references/vv-schema.md).
- **`scripts/skill-vv.js`** is a Node CLI that reads and records that state. Any vendor's agent can run it: `check`, `status`, `record result`, `record decline`, `bug locate`, and `bug log`.
- **`hooks/session-start.js`** runs `check` at session start on Claude Code, and **`hooks/bug-prompt.js`** routes `/<skill> #bug <report>` prompts to `skill-vv:bug-report`. Other vendors run the same `check` command from their instruction file.
- **`skills/skill-vv/SKILL.md`** is the workflow the agent follows.

Results from installed copies go to `~/.local/state/skill-vv/`. Results kept with a skill are written back into its source `VV.md` with `record result ... --into <VV.md>`.

## Install

```sh
/plugin install skill-vv --marketplace gnomatix/gnomatix-oss-skills
```

- **Claude Code**: `/plugin install skill-vv@gnomatix-oss-skills`, then `/skill-vv` or `/gnox:skill-vv`.
- **Every other agent**: the skill folders under [`plugins/skill-vv/skills/`](skills/) follow the cross-CLI [Agent Skills](https://agentskills.io) format (`mise skills sync --prune`, or per-CLI install paths in the root `README.md`).

## Stand-Alone & Complementary Plugins

- **Stand-alone**: `skill-vv` installs and operates independently for any project or single installed skill that ships a `VV.md`.
- **Complements when installed**:
  - **Every marketplace plugin with a `VV.md`**: checks its required and optional local tools, surfaces `mise` / `deps/` installation commands, tracks per-model/platform V&V status, and resolves declared `complements:` pairings.
  - **`gnox`**: pairs `skill-vv`'s per-skill readiness report with `/gnox:skill-vv` command routing and session-wide GNOMATIX namespacing.

## Optional Local Tools

- **Baseline requirements**: `node` (`mise use -g node@lts`) and `js-yaml` (`mise use -g npm:js-yaml@4.1.0`, resolved solely from trusted `mise` data directories).
- **Optional developer tool**: `git-crypt` unlocks encrypted bug-report storage under `<repo>/dev/<skill>/bugs/` in GNOMATIX development checkouts; end-user installs log locally to `~/.local/dev/<skill>/bugs/` without `git-crypt`.

## Bug reports: `/<skill> #bug <report>`

Typing `/<skill> #bug <what went wrong>` for any skill routes the prompt to `skill-vv:bug-report`, so the skill's normal task doesn't run. The bug-report skill works through the bug with you, reproducing it where it can, and records it. What happens next depends on who is reporting:

- **Developer:** the skill sits in a git checkout outside the plugin cache (opted into with `--developer`).
  - The record goes to `<repo>/dev/<skill>/bugs/`, which is git-crypt encrypted in GNOMATIX repos.
  - The bug is fixed then and there, or you're told directly what blocks the fix. An open bug gets a beads issue, not an entry in the skill's files.
  - A V&V failure is recorded in its `VV.md`.
- **End user:** an installed copy, which is never edited.
  - The record goes to `~/.local/dev/<skill>/bugs/`.
  - With approval of the exact text, it opens a GitHub issue upstream.
  - Or it patches the skill in your own fork, investigating under `~/.local/dev/<skill>/`, and can send the fix back as a pull request.

CLI: `skill-vv bug locate <skill>` and `skill-vv bug log <skill> ...`.

## Project settings

The settings file is optional. It lives at `<project>/.claude/skill-vv.local.md`, and its frontmatter holds the settings:

```markdown
---
enabled: true                  # false turns skill-vv off in this project
agent: claude-code             # default when --agent is not given
roots: [./plugins]             # extra directories to scan, relative to the project
ignore: [example-local-skill]  # skills not to prompt for in this project
---
```

Keep it out of git with `.claude/*.local.md`. The CLI reads it from the current directory, or from `--project <dir>`. The hook reads it from the session's working directory. Invalid values are reported, and the defaults are used in their place.

## Tests

```sh
node --test plugins/skill-vv/test/skill-vv.test.js
```

## Hook audit (2026-11-23)

Inspected repository commit: `6d155cd`. [`hooks/hooks.json`](hooks/hooks.json) registers two default command hooks with no matcher: `SessionStart` → `node "${CLAUDE_PLUGIN_ROOT}/hooks/session-start.js"`; `UserPromptSubmit` → `node "${CLAUDE_PLUGIN_ROOT}/hooks/bug-prompt.js"`. The audit changed no registrations or implementations.

### Verified behavior and effects

- **SessionStart** calls `vv.check()` with payload model/cwd and hardcoded agent `claude-code`, then emits pending requirements/procedures (`hooks/session-start.js:28–41`). `lib/vv.js:436–478` reads project settings, the full local results JSONL and decline store, installed-plugin registry, discovered `VV.md` files and topology. `findVvFiles()` scans roots to depth three without descending symlink entries (`:239–274`). Requirement checks inspect PATH/file/env presence; they do not execute commands (`:282–308`). The hook performs no direct writes, child processes, network or inference. It can load an external js-yaml package from trusted mise paths (`:28–98`); arbitrary external package internals are not benchmarked by this audit.
- **UserPromptSubmit** parses `/<skill> #bug <report>` and injects a routing instruction for `skill-vv:bug-report`; ordinary prompts emit nothing (`hooks/bug-prompt.js:21–35`; `lib/bug.js:212–222`). It loads `bug.js` and transitively `vv.js`, but does not call their discovery, record, issue-opening or file-write functions. The entire report text is embedded without a size cap. No direct network, subprocesses, writes or inference.
- **Downstream instructions are distinct from execution.** `lib/vv.js:490–527` tells the agent to handle requirements before other work, auto-install some dependencies, ask about others, run approved procedures, and record outcomes. The hook does not itself install, run V&V, open issues or write records. If the agent follows those instructions, CLI recording writes `~/.local/state/skill-vv/results.jsonl`/`declined.json`, and `--into` can rewrite source `VV.md` (`:539–569`); tests/installers and bug workflows can have further process/network/model costs.

### Defaults, opt-outs and contradictions

The enabled plugin scans all discovered registered skills at **session start**, not just the next skill's first use. It has no per-session “already checked” cache; `SessionStart` has no source filter. This broadens the timing of the first-real-use workflow described above and in `skills/skill-vv/SKILL.md:3,24–42`.

Project `.claude/skill-vv.local.md` defaults to `enabled: true`, empty roots and ignore lists (`lib/vv.js:370–433`). `enabled: false` stops `check()` only **after YAML settings load**. When js-yaml is absent, even that disabled configuration reaches the missing-dependency instruction to install without asking (`hooks/session-start.js:37–39`); an isolated fixture reproduced this. The prompt-routing hook never reads these settings, so the earlier statement that `enabled: false` turns skill-vv off is incomplete. `ignore` suppresses named status output after manifests have been loaded, not discovery/loading cost. `SKILL_VV_NO_INSTALLED=1` suppresses installed VV-file discovery, but `check()` still reads the registry and performs topology discovery; it is not a total user-scan opt-out (`lib/vv.js:257–274,445–456`).

For an installed source, a missing requirement whose install string matches `isMiseInstall()` enters the “install now, without asking” list, **including `optional: true` requirements** (`lib/vv.js:21–24,498–507`). Other/project-source commands require an approval instruction. This differs from the existing README and skill workflow's offer/ask wording. The missing-js-yaml branch has its own unconditional install instruction. These are emitted instructions, not automatic subprocess installation by Node. A comment naming an author/date is not independently sufficient authorization evidence.

Requirement declines are persistent and keyed by skill/requirement; procedure records use skill/procedure/model/platform, without skill version or content hash (`lib/vv.js:313–344,539–569`). A latest `deferred` result suppresses a prompt (`needed` is true only with no result or latest fail); a code update does not automatically invalidate an old pass. Presence checks do not establish executable version, permissions, authentication or runtime functionality.

There is no cross-harness registration installer in this plugin. The documented alternative is an instruction-file line directing another agent to run the CLI (`skills/skill-vv/SKILL.md:58–60`), which is model-mediated rather than a registered native hook. No cross-harness runtime was tested.

### Cost evidence

Isolated direct-Node Linux measurements: 30 fresh runs after one discarded warm-up; Node v22.22.1, x64/WSL2; copied implementations, synthetic HOME/cwd/XDG, minimal environment, no installed manifests, network/child spawning blocked by preload:

| Case | Median / p95 wall ms | stdout / additionalContext bytes |
|---|---:|---:|
| Session check, empty fixture | 122.68 / 137.12 | 0 / 0 |
| Ordinary prompt | 136.80 / 188.15 | 0 / 0 |
| Synthetic bug prompt | 132.76 / 173.04 | 329 / 241 |
| `enabled: false`, js-yaml absent | 120.97 / 140.55 | 270 / 192 |

These include process startup/guard loading, exclude harness/model processing, and **are not Windows timings or populated-skill/YAML benchmarks**. Static work scales with scanned directories, total manifest/results bytes, requirement/PATH candidates and procedure/result comparisons. A quiet result still incurs scans. Pending-report size grows with requirements/procedures; bug output grows with prompt report size. No fixed downstream model-call budget is enforced. Token counts, dollar cost, network/install latency and benefit remain unmeasured; the 10/5-second hook timeouts are limits, not measured costs.

### Provenance and My audit assessment

`63b0b57` introduced the SessionStart check; `15f3ea2` project settings/trusted YAML resolution; `367077b` bug routing; `a8ae88a` the mise auto-install instruction; `b8bc491` complementary topology. These are implementation provenance. Original authorization for each behavior was not independently established by this subset audit; code comments and agent prose do not supply it.

**My audit assessment:** The readiness check and bug router implement advertised features, but the CLI/explicit bug-report skill can provide those capabilities without the native hooks. Session-wide scanning is an automatic policy distinct from checking a skill at first use. Auto-installing instructions for optional tools, requiring YAML to recognize a disable setting, and retaining pass/deferred records across source updates affect that policy's behavior. The costs of the checks and any resulting test/model work must be assessed separately; no benefit, removal decision or configuration change is inferred here.

<!-- BEGIN: gnomatix-license-include -->
## License

**[Business Source License 1.1](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE)** (`BUSL-1.1`). The source is available, but this is not OSI open source.

**Commercial use is strictly prohibited without a paid commercial licensing / usage agreement with GNOMATIX.** Use by or for any government, government agency or charity is commercial use. Contact GNOMATIX first to arrange either of these:
- an ongoing support & development agreement
- a reasonable one-time usage fee, paid via [Buy Me a Coffee](https://www.buymeacoffee.com/gnomatix)

Both support continued development work on GNOMATIX projects. Contact: [`sales@gnomatix.com`](mailto:sales@gnomatix.com) or [LinkedIn](https://www.linkedin.com/company/gnomatix). General product support: [`support@gnomatix.com`](mailto:support@gnomatix.com).

The full terms, including the Additional Use Grant, the Change Date and the Change License, are in [`LICENSE`](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE).
<!-- END: gnomatix-license-include -->
