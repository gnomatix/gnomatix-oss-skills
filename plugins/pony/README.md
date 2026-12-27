# pony

![pony](assets/images/pony-banner.jpg)

> An [Agent Skill](https://agentskills.io) that gives you a one-token flag for a reply that performed instead of answering: `/pony 7`. No note needed; the agent finds the passage, names the rule it broke, logs it with the severity you gave, re-answers plainly, and stops. The name is "dog and pony show".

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

- `pony`: showboating is explaining your own systems back to you, pronouncing on what your hardware can do, hedging or verifying what you said, compliments, quips, flourishes and pace nudges, advice framing, or answering a different question to show range. `/pony N` (N from 1 to 11; absent means unrated) makes the agent quote the passage, name the rule, log the instance to the project's `feedback_professional-courtesy.md` memory (or `~/.local/state/pony/log.md` where the project has no memory directory) with `#showboating`, `#sbN` and the subgenre tags (`#ego`, `#pomp`, `#lazy`, `#refuse`, `#wrong`, `#syco`), re-answer in one or two sentences, and stop. The burden of proof is on the agent.
- `/pony #hud` (or `#hud on`, `#hud off`; with `pony-play` installed, also `/mode #sged #hud`) switches the HUD footer: one line at the end of every reply with the flag count and the last flag's tags. Your own footer format goes in `~/.config/pony/hud.md`. State: `~/.local/state/pony/hud.json`, set by `node skills/pony/scripts/hud.mjs toggle|on|off|status`.
- `/pony #sged [note]` runs the Dipshit Protocol, the author's Gemini CLI `/dipshit` command (`skills/pony/references/dipshit.toml`): an immediate self-audit of the session against every active rule, each breach named and corrected in the same reply. With the `pony-play` plugin installed, its `/sged` runs the same protocol; without it, this works alone.

The author's epithet-to-subgenre table and his terms ship compressed in `skills/pony/references/lexicon.rules` (`BASE64(word):value`, the form of the GNOMATIX sanitization skill), so no expletive appears in plain text in this plugin. `node skills/pony/scripts/epithets.mjs` decodes it (`decode`), finds the epithets in a message and prints their tags (`match [--tags] <file|->`), prints a term by role (`term <role>`), and encodes a new row (`encode <word>`). Node 18 or later, no dependencies. Tests: `node plugins/pony/test/run.js`.

## Install

- Claude Code: `/plugin install pony@gnomatix-oss-skills`, then `/pony 7` or `/gnox:pony 7`.
- Every other agent: the skill folder [`plugins/pony/skills/pony/`](skills/pony/) follows the cross-CLI [Agent Skills](https://agentskills.io) format (`mise skills sync --prune`, or per-CLI install paths in the root `README.md`).

## Hooks

One, on UserPromptSubmit: `hooks/hud.js`. While the HUD is on it adds the instruction to end the reply with the HUD footer (the count of logged flags and the tags of the last one); while the HUD is off it prints nothing. Pure Node, no subprocess; on any failure the prompt passes through.

## Verification and validation

`VV.md` lists the V&V procedures (a rated flag, an unrated one, an epithet in the flag message, the HUD switch and footer, the Dipshit audit, and the automated test suite) and the record of where they have passed.

## Hook audit (2026-11-23)

**Current versus installed.** This checkout is version 0.2.2 and registers one UserPromptSubmit Node command in [hooks/hooks.json](hooks/hooks.json). The inspected Windows Claude cache at `/mnt/c/Users/brett/.claude/plugins/cache/gnomatix-oss-skills/pony/0.1.12` has version 0.1.12 in its manifest and **no hooks directory**. Its README states that it has no hooks. Checkout behavior must not be assigned to that installed version.

**Behavior and writes.** The current hook runs even when the HUD is off, reads its state JSON and returns silently unless `hud === true`. When on, it reads the state log and a memory file located relative to an absolute transcript path, plus an optional custom footer file. It counts lines containing #showboating, selects the final encountered matching line's tags, and injects an instruction to append a footer. It does not render or enforce that footer itself. Counts are not deduplicated or session-filtered; “last” follows file iteration, not timestamp comparison. Evidence: `hooks/hud.js:20-82`.

The hook writes no files. The separately invoked `skills/pony/scripts/hud.mjs` writes state through mkdir/temp-file/rename for on/off/toggle; status is read-only. The epithet helper is not imported by the hook. Evidence: `skills/pony/scripts/hud.mjs:26-38`.

**Cost and calls.** The hook uses Node filesystem/OS/path built-ins, with no child process, network or model API call. Off still costs Node startup and state-file access on each prompt. On additionally reads the full log inputs and custom footer, so I/O/allocation grow with their total bytes. Custom context has no explicit size cap. Injection and any generated footer add model tokens, with actual latency/RSS, token counts, monetary costs and efficacy unmeasured. The five-second timeout is a limit, not a measurement. Installed 0.1.12 has no plugin hook cost from this later implementation.

**Default and required feature.** Registration is on in the checkout; HUD injection defaults off unless state explicitly enables it. The hook is required for the implemented automatic footer reminder, not for the core rated-flag, logging, correction or self-audit skill. No dedicated cross-harness hook installer is supplied here.

**My audit assessment.** The implementation supports an optional reminder feature, with counting limitations. It does not mechanically ensure a footer or establish that the additional per-prompt work is necessary for the core skill.

**Provenance.** `218a1e655350f6fe125d9add8ee29813952e99d6` introduced the HUD on 2026-11-12, after the inspected installed version. Static audit only; no hook, toggle or benchmark was run.

<!-- BEGIN: gnomatix-license-include -->
## License

**[Business Source License 1.1](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE)** (`BUSL-1.1`). The source is available, but this is not OSI open source.

**Commercial use is strictly prohibited without a paid commercial licensing / usage agreement with GNOMATIX.** Use by or for any government, government agency or charity is commercial use. Contact GNOMATIX first to arrange either of these:
- an ongoing support & development agreement
- a reasonable one-time usage fee, paid via [Buy Me a Coffee](https://www.buymeacoffee.com/gnomatix)

Both support continued development work on GNOMATIX projects. Contact: [`sales@gnomatix.com`](mailto:sales@gnomatix.com) or [LinkedIn](https://www.linkedin.com/company/gnomatix). General product support: [`support@gnomatix.com`](mailto:support@gnomatix.com).

The full terms, including the Additional Use Grant, the Change Date and the Change License, are in [`LICENSE`](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE).
<!-- END: gnomatix-license-include -->
