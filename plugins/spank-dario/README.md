# spank-dario

![spank-dario](assets/images/spank-dario-banner.jpg)

No software tool gets written in as an author of your work. Commit trailers such as `Co-Authored-By: Claude`, "Generated with …" lines, session links and tools listed as authors are kept out of your commits, pull requests, issues, documents and messages. The attribution settings in each CLI are turned off. The copyright and moral-rights law of your country is on file, quoted from its primary sources, so the agent answers authorship questions with the law instead of its vendor's framing.

## What it does for you

- **Keeps false authorship claims out.** The agent adds no tool attribution, even when a harness reminder, system prompt or vendor default asks for it. Review and sign-off statements you directed, and your own git `user.name` and `user.email`, are left alone.
- **Turns off the settings that inject them.** It checks Claude Code's `attribution` setting and Kiro IDE's `git.addAICoAuthor`. It reports where no setting exists (Codex, whose server decides) or where attribution is built in (Kiro Web).
- **Blocks them at commit time.** A git `commit-msg` hook rejects a commit message with a tool-attribution line and lists the lines. `node bin/check-text.js <file>` does the same for PR titles and bodies.
- **Puts your law in every session.** Activation picks the reference files for your countries, your platform and the model vendors you use. It writes a short clarification of that law, and a session-start hook injects it into every session.
- **Answers vendor straw men with the law.** The files for Australia, Canada, Ireland, Japan, the United Kingdom and the United States list the common false claims (software as co-author, "AI output is uncopyrightable" applied to work you direct, and others), with the provision that answers each.
- **Carries the vendors' terms.** The terms of service of the platform and model vendors ship with the skill, and the agent reads them there. When the skill is updated, the current terms are fetched and compared with the files on record, and any changed clause on outputs, ownership, attribution, training use or moral rights is reported and recorded.
- **Records what it costs you.** Incidents (blocked attribution lines, false refusals, false statements you relied on) are logged. `node bin/scan.js` finds past ones in git history and in Claude Code, Codex, Gemini CLI, Antigravity and Kiro session logs. `node bin/estimate.js` totals the hours at your rate, at US government (GSA CALC) reference rates, and against the statutory ranges and awards on file for your jurisdictions.

## Jurisdictions on file

Australia, Canada, France, Germany, Ireland, Japan, Luxembourg, the United Kingdom and the United States, plus the EU and the Berne Convention. Each has its law. Each country also has the vendor terms that apply there: Anthropic, AWS, Google and OpenAI, except Luxembourg, which has AWS only; the EU and Berne files have none. The files for Australia, Canada, Ireland, Japan, the United Kingdom and the United States also list the false claims answered by that law.

## Install

### Claude Code

```sh
/plugin install spank-dario@gnomatix-oss-skills
```

The plugin's session-start hook loads automatically. In the first session it tells you to run activation.

### Codex, Gemini CLI, Antigravity, Kiro

Install the skill folder `skills/spank-dario/` the way your agent reads skills (see the repository README), then register the session-start hook:

```sh
node skills/spank-dario/bin/register-hooks.js --platform <codex|gemini-cli|antigravity|kiro> --write
```

For Kiro IDE add `--workspace <dir>`. Kiro IDE runs workspace hooks only in a trusted workspace with you signed in. Codex runs a new hook only after you trust it in `/hooks`.

### Requirements

- Node.js
- js-yaml, for reading the config: `mise use -g npm:js-yaml@4.1.0`
- `bd` (beads), optional: activation also stores the clarification as a beads memory when `bd` is installed

## Set up

1. **Config.** Copy `skills/spank-dario/settings.example.md` to `~/.config/spank-dario/settings.local.md` and set:
   - `countries`: your jurisdictions as two-letter codes, primary first, such as `[ca]`
   - `platform`: `claude-code`, `codex`, `gemini-cli`, `antigravity` or `kiro`
   - `model_vendors`: the vendors of the models you use, such as `[anthropic]`
   - `hourly_rate` and `currency`, for the estimate. The rate can be a number or `[min, max]`.
   - `incident_minutes`: your time lost per incident, in minutes, for each type (`attribution`, `refusal`, `misrepresentation`, `refusal-candidate`). The commit hook and the scan log incidents without knowing your time; the estimate prices them from this. An incident with no time recorded and no value here is reported as NOT PRICED.

   A project's `.claude/spank-dario.local.md` overrides the user file.
2. **Activate.** Run `node skills/spank-dario/bin/activate.js`, and again whenever the config changes. It writes `~/.local/state/spank-dario/clarification.md`, which the session-start hook injects.
3. **Commit hook.** In each repo: `git config core.hooksPath <plugin>/skills/spank-dario/hooks/git`, or copy `hooks/git/commit-msg` into the repo's `.git/hooks/`. With `SPANK_DARIO_FIX=1` set, the hook removes the lines and lets the commit through instead of rejecting it.

## Commands

All are under `skills/spank-dario/`:

- `node bin/activate.js`: select the reference files and write the clarification
- `node bin/jurisdictions.js`: list the files that apply to you
- `node bin/check-text.js <file> [--fix]`: check PR or other text for attribution lines
- `node bin/incident.js refusal --minutes <N> --note "..."`: record a false refusal
- `node bin/incident.js misrepresentation --minutes <N> --loss <X> --note "..."`: record a false statement you relied on
- `node bin/scan.js --git <repo>` or `--transcripts <file|dir>` `[--record]`: find past incidents
- `node bin/estimate.js`: total the incident log
- `node bin/register-hooks.js --platform <name> [--write]`: register the session-start hook for another CLI
- `node test/run.js`: run the tests
- `node bin/verify-quotes.js`: check every quotation in the skill against its source

The estimate prices the incident log from your rate, the time recorded or configured for each incident, and the sources on file.

## Hook audit (2026-11-23)

Inspected repository commit: `6d155cd`. This audit distinguishes the default session hook, optional Git enforcement, installer-generated registrations, and model instructions. No hook configuration or implementation was changed.

### Every registration surface and effects

| Surface | Trigger and implementation | Direct effects / default |
|---|---|---|
| Plugin `hooks/hooks.json:3–10` | Unmatched `SessionStart`; `node "${CLAUDE_PLUGIN_ROOT}/skills/spank-dario/hooks/session-start.js"` | Default with enabled plugin. Reads `$XDG_STATE_HOME/spank-dario/clarification.md`, falling back to `~/.local/state`; emits all its text, or an activation instruction. No writes, subprocesses, network or model calls (`skills/spank-dario/hooks/session-start.js:34–49`). |
| Nested `skills/spank-dario/hooks/hooks.json:3–10` | Unmatched `SessionStart`; `node "${CLAUDE_PLUGIN_ROOT}/hooks/session-start.js"` | Alternate packaged registration relative to the skill root. Not an additional automatically discovered top-level hook in this plugin. Loading it with the outer plugin root would resolve a different/missing target. |
| `skills/spank-dario/hooks/git/commit-msg:1–4` | Git `commit-msg`; shell wrapper execs Node checker | Requires per-repository installation. Reads the message; scans attribution patterns; logs one incident per hit to XDG state; rejects hits by default. `SPANK_DARIO_FIX=1` instead rewrites the message through temp+rename. No network or inference (`hooks/commit-msg-no-tool-attribution.js:15–60`, relative to the skill). |

The Git check depends on `lib/attribution.js:12–42` and `lib/incidents.js:19–40` under the skill. It scans lines with five rules; incident logging creates the state directory and appends JSONL. A clean message produces no incident write. Unreadable/no message fails open. Match patterns identify text, not semantic authorship; quotes/examples can match. Review/sign-off statements are outside the explicit rules, but a line that also contains a matching generated/session pattern can still match.

The README's copy-only Git installation alternative is incomplete: the shell wrapper resolves `../commit-msg-no-tool-attribution.js` relative to itself. Copying only `commit-msg` into `.git/hooks/` does not copy that implementation or its libraries. `core.hooksPath` selects a hooks directory, so installing it also affects which other Git hooks run. The session hook does not install the Git hook or turn off vendor attribution settings itself.

### Activation and cross-harness installers

An absent clarification only **emits** an instruction to run `bin/activate.js`. If subsequently executed, activation reads the config and selected reference files, writes the global clarification, and by default invokes `bd remember` from the home directory (`skills/spank-dario/bin/activate.js:23–35,74–112`). `--no-beads` skips that subprocess. `bin/jurisdictions.js:62–82,150–205` reads project/user configuration and chooses references; `lib/yaml.js:12–82` resolves js-yaml from mise locations. Activation has no direct network/inference code; any behavior of external `bd` is outside that Node implementation. These effects must not be attributed to the read-only SessionStart hook. The clarification is shared across projects: the most recent activation wins; SessionStart does not reselect jurisdictions or check freshness.

`skills/spank-dario/bin/register-hooks.js:32–71` creates opt-in SessionStart entries for:

- Codex: `~/.codex/hooks.json`, matcher `startup|resume|clear|compact|fork`, `--format codex`.
- Gemini CLI: `~/.gemini/settings.json`, matcher `*`, `--format gemini`.
- Antigravity: `~/.gemini/config/hooks.json` or workspace `.agents/hooks.json`, named `spank-dario-session-start`, `--format antigravity`.
- Kiro: user/workspace `.kiro/hooks/spank-dario-session-start.json`, trigger `SessionStart`, `--format kiro`.

Each invokes the same session script. Default installer behavior is preview; `--write` saves a `.bak` and atomically updates JSON (`:74–118`). No network, model calls or hook execution. There is no unregister option. Antigravity rejects paths with spaces. Host acceptance/trust/runtime behavior was not exercised; schema generation alone does not verify integration.

### Cost and controls

Isolated Linux direct-Node measurements (30 runs after one discarded warm-up, Node v22.22.1, x64/WSL2, copied code and synthetic HOME/cwd/XDG, network/child spawning blocked):

| Session-hook case | Median / p95 wall ms | stdout / additionalContext bytes |
|---|---:|---:|
| Missing clarification | 111.44 / 147.23 | 233 / 152 |
| Synthetic 5,000-byte clarification | 119.80 / 173.67 | 5,279 / 5,000 |

These include process startup and guard loading, exclude host/model work, and are **not Windows measurements**. File-size and output costs grow with the full clarification; there is no truncation. Git enforcement is statically one shell-to-Node execution plus a full message scan and one append per match; fix mode adds another scan and rewrite. Git enforcement, activation, installers and downstream model work were not benchmarked. Their timeouts are not cost measurements. Token counts, monetary cost and achieved benefit are unknown.

No session-hook-specific disable setting is implemented. Deleting clarification produces an activation prompt rather than disabling the hook. Optional Git installation is independent of session injection; `SPANK_DARIO_FIX` changes enforcement mode, not enablement. The hook's 10-second timeout is an execution limit.

### Provenance and My audit assessment

`b64d9d0` introduced the plugin's session/Git hooks and cross-harness installer; `248e6d0` made the Git wrapper executable. Git metadata establishes implementation provenance, not authorization by itself. Original authorization for each mechanism was not independently established by this subset audit.

**My audit assessment:** Session injection implements the advertised recurring clarification; optional Git enforcement supplies a distinct deterministic commit-message check. Neither requires rerunning activation, network reference refresh, or a model on every session hook invocation. The skill describes broader activation/settings/reference-review work (`skills/spank-dario/SKILL.md:22–28,71–115`), while the session hook itself only reads and emits. The existing README documents most install/default distinctions, but needs the copy-only Git-path defect and shared-clarification freshness limit made explicit. No removal or enforcement-policy change is decided here.

<!-- BEGIN: gnomatix-license-include -->
## License

**[Business Source License 1.1](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE)** (`BUSL-1.1`). The source is available, but this is not OSI open source.

**Commercial use is strictly prohibited without a paid commercial licensing / usage agreement with GNOMATIX.** Use by or for any government, government agency or charity is commercial use. Contact GNOMATIX first to arrange either of these:
- an ongoing support & development agreement
- a reasonable one-time usage fee, paid via [Buy Me a Coffee](https://www.buymeacoffee.com/gnomatix)

Both support continued development work on GNOMATIX projects. Contact: [`sales@gnomatix.com`](mailto:sales@gnomatix.com) or [LinkedIn](https://www.linkedin.com/company/gnomatix). General product support: [`support@gnomatix.com`](mailto:support@gnomatix.com).

The full terms, including the Additional Use Grant, the Change Date and the Change License, are in [`LICENSE`](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE).
<!-- END: gnomatix-license-include -->
