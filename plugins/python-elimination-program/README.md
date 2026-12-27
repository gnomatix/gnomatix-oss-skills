# python-elimination-program

![python-elimination-program](assets/images/python-elimination-program-banner.jpg)

> A coordinated set of [Agent Skills](https://agentskills.io) plus a harness-level millenial-crybaby-spanking hook for projects where Python is not used.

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

## What this plugin does

For projects where the development environment doesn't use Python, this plugin enforces that decision against AI agents that would otherwise drift toward Python by default. Every consideration of Python is routed through three sequential gates before any Python is written:

1. **`whacking-day`** — the entry point. Scopes the request (using a Python-implemented CLI tool is out of scope) and runs the tree itself: zartan, then old-willy. The user is asked only when Python survives both.
2. **`zartan`** — verifies no credible non-Python alternative exists in npm / crates.io / pkg.go.dev / native CLI / the project's existing stack; auto-rejects if one does.
3. **`jake-the-snake`** — executes the approved proposal under strict process discipline (planning doc, OOP, type hints, step-by-step approval, audit trail).

A fourth skill, **`old-willy`**, runs *orthogonal* to the gate chain rather than inside it. The three gates decide procedurally whether Python is written; `old-willy` decides whether the *reason claimed for writing it* is true. Whenever an agent emits "Python is the best tool for X," `old-willy` forces a per-task merit-rigor test against best-in-class alternatives with citations — and almost always returns that the underlying claim was not supportable. The actual reason for using Python is then named honestly (ecosystem mandate, team-skill contingency, or human-cognitive-load) instead of being laundered as "best tool."

The optional harness-level millenial-crybaby-spanking hook enforces all of this at the tool-execution boundary by blocking Python-invoking shell commands unless an open authorization exists in `<project>/.claude/python-authorizations/log.jsonl`.

## Why Python is disfavored

Python's well-documented industry-scale problems — three decades of broken packaging (distutils → setuptools → easy_install → pip → virtualenv → wheels → pipenv → poetry → conda → uv → hatch), unreliable dependency resolution, GIL-bound concurrency, runtime performance penalties, deployment friction, and a type system retrofitted long after the language shipped — make it a poor default for most modern application work.

The problems Python's evangelists claimed it would solve were not solved; in many cases they were made worse by Python itself. Most visibly: the Python 2 → 3 migration fractured the ecosystem for over a decade, broke libraries on a vast scale, forced wholesale rewrites across the industry, and ultimately delivered "improvements" that were either marginal or introduced their own dysfunctions.

The plugin enforces "if you can't manage your dependencies, you shouldn't have them" at the gate, not the post-mortem.

## Skills

| Skill | Role |
|---|---|
| [`whacking-day`](skills/whacking-day/SKILL.md) | Detects Python proposals/mentions; forces a justification + user-approval gate; logs the authorization to `.claude/python-authorizations/log.jsonl` along with a proposal file. |
| [`zartan`](skills/zartan/SKILL.md) | The objective second gate. Researches whether credible non-Python alternatives exist (npm, crates.io, pkg.go.dev, native CLI, project's existing stack). Auto-rejects if any are found, regardless of prior approval. |
| [`jake-the-snake`](skills/jake-the-snake/SKILL.md) | Executes Python only after both gates have cleared. Enforces strict process: planning doc, full OOP, complete docstrings, type hints, step-by-step user approval, no scope creep. |
| [`old-willy`](skills/old-willy/SKILL.md) | The merit-rigor test, orthogonal to the gate chain. Activates whenever an agent emits — or relies on — a "Python is the best tool for X" claim. Forces per-task identification of the actual best-in-class candidate language/tool with authoritative citation, scores Python against it on the C3 criteria (correctness, performance, maintainability, deployability, security, portability, longevity, cost of operation), and disqualifies wins that reduce to ecosystem mandate, team-skill contingency, or "easier for human authors." Almost always returns that the "Python is best" claim was not supportable, forcing the actual reason for using Python (mandate / team / human-ease) to be named honestly instead of laundered as merit. |

![old-willy](assets/images/old-willy-computer-lab-panel.jpg)

## Install

### Claude Code (with the millenial-crybaby-spanking hook)

From the parent marketplace repo:

```sh
/plugin marketplace add gnomatix/gnomatix-oss-skills
/plugin install python-elimination-program@gnomatix-oss-skills
```

This installs the four skills AND auto-registers the `PreToolUse` millenial-crybaby-spanking hook (defined in [`hooks/hooks.json`](hooks/hooks.json)). Updates flow via `/plugin update`.

### Manual Claude Code install (skills only, no hook)

```sh
mkdir -p ~/.claude/skills
cp -r plugins/python-elimination-program/skills/* ~/.claude/skills/
```

To enable the millenial-crybaby-spanking hook without using the plugin install path, see [`hooks/README.md`](hooks/README.md).

### Other CLIs (cross-CLI Agent Skills & hook-capable harnesses)

Each folder under [`skills/`](skills/) follows the cross-CLI [Agent Skills](https://agentskills.io) standard (`mise skills sync --prune`, or per-CLI install paths in the root `README.md`). The pure-Node `PreToolUse` hook in [`hooks/whacking-day-millenial-crybaby-spanking.js`](hooks/whacking-day-millenial-crybaby-spanking.js) reads standard JSON hook stdin/stdout and can be wired into any CLI harness that supports `PreToolUse` / `BeforeTool` command hooks; on CLIs without hooks, the four Agent Skills enforce the gate sequence directly.

## How the gates interact

The three sequential gates control procedurally whether Python is written. `old-willy` runs orthogonally to the chain — it tests the *truthfulness of the rationale* being used to enter the chain in the first place.

```
                  ┌──────────────────────────────────┐
                  │  "Python is the best tool" claim │ ← old-willy fires
                  │  (or rationale for entering the  │   here, every time,
                  │   gate chain that rests on one)  │   independent of
                  └─────────────┬────────────────────┘   the gate state.
                                │
                  ┌─────────────▼────────────────────┐
                  │            OLD WILLY             │
                  │  (per-task merit-rigor test;     │
                  │  best-in-class identified with   │
                  │  citation; Python scored on the  │
                  │  C3 criteria against it; C4-C6   │
                  │  disqualifiers checked)          │
                  └─────────────┬────────────────────┘
                                │  honest finding recorded; if the rationale
                                │  was "Python is best," that claim is now
                                │  either supported by evidence or replaced
                                │  by the actual reason (C4 / C5 / C6).
                                ▼
       Python mention/proposal still under consideration
                                │
                                ▼
                  ┌────────────────┐    user declines    ┌──────────┐
                  │  whacking-day  │────────────────────▶│  denied  │
                  │  (gate 1: user │                     └──────────┘
                  │   approval)    │
                  └───────┬────────┘
                          │ user approves
                          │ proposal + log entry written
                          ▼
                  ┌────────────────┐  alternative found  ┌──────────┐
                  │     zartan     │────────────────────▶│ revoked  │
                  │  (gate 2:      │                     └──────────┘
                  │   research; uses old-willy's
                  │   per-criterion framework)
                  └───────┬────────┘
                          │ no credible alternative; cleared
                          ▼
                  ┌────────────────┐
                  │ jake-the-snake │  ← executes under the proposal,
                  │   (executor)   │    OOP + docs + type hints,
                  └────────────────┘    step-by-step approval, audit log
```

Authorization records (and proposals) live at `<project>/.claude/python-authorizations/`. Append-only JSONL plus per-authorization markdown proposal files. `old-willy` findings, when produced in support of an authorization, are recorded alongside as comparative-rigor evidence so the proposal's stated reason for Python use survives later audit.

## Layout

```
plugins/python-elimination-program/
├── .claude-plugin/
│   └── plugin.json           # plugin manifest (Claude Code)
├── README.md                 # this file
├── skills/                   # cross-CLI Agent Skills
│   ├── whacking-day/SKILL.md
│   ├── zartan/SKILL.md
│   ├── jake-the-snake/SKILL.md
│   └── old-willy/SKILL.md
└── hooks/                    # pure-Node PreToolUse millenial-crybaby-spanking hook
    ├── hooks.json
    ├── whacking-day-millenial-crybaby-spanking.js
    ├── settings.example.jsonc
    └── README.md
```

## Credits

Naming references:
- **Whacking Day** — *The Simpsons* (S4E20, 1993).
- **Saint Patrick** — purifier and defender of green lands from snakes.
- **Florida Fish & Wildlife Conservation Commission**, **Florida Department of Environmental Protection**, and the **South Florida Water Management District's [Python Elimination Program](https://www.sfwmd.gov/our-work/python-program)** — for the actual ongoing fight against the python in the Everglades.
- **Zartan** — master of disguise; killer of Serpentor in *G.I. Joe: A Real American Hero* #76 ("All's Fair", September 1988, Marvel, Larry Hama); joined the *Snake Hunt* arc (#266–275, IDW) to recover Snake-Eyes from Cobra; lairs in the Florida Everglades.
- **Jake "The Snake" Roberts** — professional wrestler, kept a python.
- **Old Willy** — Stanley Lee Wilson (1941–2022), high-school math, physics, and computer science teacher in St. Catharines, Ontario. Dropped out of his PhD program at MIT after his thesis project was scooped — a principled exit on integrity grounds, not a failure of capability. Earlier turned down an NHL goaltending career with the Chicago Blackhawks to attend university; played with Stan Mikita on the Blackhawks' St. Catharines farm team before walking away. Spent his working life teaching the rigorous, defensible answer to teenagers who would otherwise have settled for the popular one. The `old-willy` skill is named for him because it does what he did — refuses to let "what everybody picks" stand in for "what the analysis actually supports."

<p align="center">
  <a href="https://www.legacy.com/ca/obituaries/stcatharinesstandard/name/stanley-wilson-obituary?id=39732079">
    <img src="assets/images/old-willy-tribute-oval.png" alt="In Memoriam: Stanley 'Old Willy' Wilson (March 22, 1941 – December 3, 2022)" width="260">
  </a>
  <br>
  <em>In Memoriam: <a href="https://www.legacy.com/ca/obituaries/stcatharinesstandard/name/stanley-wilson-obituary?id=39732079">Stanley Lee "Old Willy" Wilson (March 22, 1941 – December 3, 2022)</a> — Sir Winston Churchill Secondary School, St. Catharines, ON (1966–1998)</em>
</p>

## Hook audit (2026-11-23)

**Registered behavior.** [hooks/hooks.json](hooks/hooks.json) registers one Node PreToolUse command for Bash and PowerShell, not Write/Edit. It strips quoted strings and heredocs, splits selected shell operators, detects selected Python/installer/environment command forms, and checks a project authorization JSONL file. No authorization match produces a denial directing the agent into the skill workflow. Evidence: `hooks/whacking-day-millenial-crybaby-spanking.js:24-56,84-123,192-266`.

**Allowlist and authorization limits.** Any approved or in-progress entry in `cwd/.claude/python-authorizations/log.jsonl` permits detected actions; the hook does not match the action to a proposal, scope, expiry, gate results or authenticated approval. `python -m pip` passes through the stdlib allowlist before the later pip-special-case branch, including installs. `python -m venv` passes while direct virtualenv blocks. All `python -c` lengths pass, despite the short-command description. pipx and uv tool pass; other uv forms, including informational ones, are blocked without authorization. Evidence: `hooks/whacking-day-millenial-crybaby-spanking.js:127-185,209-223`.

An unquoted .py argument can cause a read-only cat/rg command to be detected. Conversely, quoted command content is removed, newlines are not a command separator in the splitter, and version-suffixed executables outside the token set can be missed. An unreadable existing authorization log can reject the asynchronous handler without a deliberately formatted allow/deny result. These mechanisms do not support the README's blanket claim to enforce every gate, or the hook README's blanket pipx-denial description. Evidence: `hooks/whacking-day-millenial-crybaby-spanking.js:84-123,192-266`.

**Writes, calls and cost.** The hook imports only filesystem/path built-ins. It performs no state write, network request, child-process launch or model API call. Proposal and authorization writes are separate agent workflow actions. Each registered tool event starts Node and parses/scans its command. Detected actions read the entire authorization log and construct latest-status entries, so time/I/O and memory grow with log size. Skill-directed research, evaluation and renewed attempts add unmeasured agent work. The 10-second timeout is not a latency measurement; actual runtime/RSS, false-positive rates, tokens and monetary costs are unknown.

**Default and required feature.** Plugin registration enables the automatic shell backstop; manual settings examples require separate wiring. No dedicated cross-harness installer is provided. This hook is required for its particular automatic denial feature, not for applying whacking-day, zartan, old-willy and jake-the-snake as skills. It neither proves completion of those procedures nor authenticates their approval.

**My audit assessment.** The skill texts provide a rationale for language/tool selection review. The inspected implementation does not establish that every Python use needs this interceptor, and its broad exemptions and project-wide status test limit the enforcement claim. The existing README also describes old-willy both before human approval and as an orthogonal check; hook code does not resolve that procedural contradiction.

**Provenance.** `6c72284dadacdb9bf1920a9ed4e6cc187bb016e6` introduced the original firewall on 2026-04-26; June changes renamed it; `50aa8cf` added prose stripping on 2026-11-04. Static audit only; no live hook or benchmark was run.

<!-- BEGIN: gnomatix-license-include -->
## License

**[Business Source License 1.1](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE)** (`BUSL-1.1`). The source is available, but this is not OSI open source.

**Commercial use is strictly prohibited without a paid commercial licensing / usage agreement with GNOMATIX.** Use by or for any government, government agency or charity is commercial use. Contact GNOMATIX first to arrange either of these:
- an ongoing support & development agreement
- a reasonable one-time usage fee, paid via [Buy Me a Coffee](https://www.buymeacoffee.com/gnomatix)

Both support continued development work on GNOMATIX projects. Contact: [`sales@gnomatix.com`](mailto:sales@gnomatix.com) or [LinkedIn](https://www.linkedin.com/company/gnomatix). General product support: [`support@gnomatix.com`](mailto:support@gnomatix.com).

The full terms, including the Additional Use Grant, the Change Date and the Change License, are in [`LICENSE`](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE).
<!-- END: gnomatix-license-include -->
