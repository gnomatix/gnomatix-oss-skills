# pony-play

![pony-play](assets/images/pony-play-banner.jpg)

> [Agent Skills](https://agentskills.io) that put the session into one of the author's interaction modes (office, coffee, work, grind, maintenance, desk, sge), adopt an organizational role, and trigger the Dipshit Protocol self-audit (sged). The mode and role texts are the author's Gemini CLI-era originals, shipped intact and read fresh on every switch.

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

- `mode`: `//office-mode`, `//office`, `//coffee-mode`, `//work-mode`, `//grind-mode`, `//maintenance-mode`, `//desk-mode`, `//sge-mode`, `//sged-mode` (or `/mode <name>`), with the exits `//ok-go` and `//grind-on`. On every switch the agent reads the mode's file from `skills/mode/references/` in full and follows it as written. The files are byte copies of the author's originals; the skill adds only a table that maps the Gemini CLI tool and file names to the running agent's.
- `role`: `/role <name>`, `//org-roles/<name>`, `//office @<name>`. The session itself becomes the role. Role definitions belong to the organization that uses them and are read from the installation (`.agents/roles/<name>.md`, `~/.config/pony-play/roles/<name>.md`, or an installed user-level `role` skill); none ship here.
- `sged` (formerly `dipshit`): `/sged`, `//sged-mode` or `/mode #sged`, with or without a note; the former `/dipshit` still runs it. `/mode #sged #hud` switches the `pony` HUD (`/pony #hud`) where that plugin is installed. Triggers the Dipshit Protocol: an immediate self-audit of the session against every active rule, each breach named with the rule it broke and corrected in the same reply.

Sources and commits are named in each skill's Origin section.

## Install

- Claude Code: `/plugin install pony-play@gnomatix-oss-skills`, then `//grind-mode`, `/mode grind` or `/gnox:pony-play`.
- Every other agent: the skill folders under [`plugins/pony-play/skills/`](skills/) follow the cross-CLI [Agent Skills](https://agentskills.io) format (`mise skills sync --prune`, or per-CLI install paths in the root `README.md`).

## Complements

- `pony` installed: `/pony N` flags the disfavored persona; these modes supply the favored ones. A `/pony` flag received in a mode is handled in full and the mode stays in force.
- `pony` absent: the three skills work alone.

## Hooks

None. A skill runs when its trigger is sent; nothing runs at session start or on each prompt.

## Verification and validation

`VV.md` lists the V&V procedures (a mode switch, mode drift, desk mode, role adoption, the SGE queue, the sged audit, the sged HUD switch, and the byte comparison of the shipped files with their sources) and the record of where they have passed.

## Hook audit (2026-11-23)

This plugin registers **no automatic lifecycle or tool hooks**: its [plugin manifest](.claude-plugin/plugin.json) contains no hook registration, and it ships no `hooks/hooks.json` or hook installer. Installing it adds no hook subprocess, recurring hook file write, hook network request, or hook model call. Skill execution and explicitly invoked commands can still consume model tokens, use tools, and write their requested outputs; those costs are separate from automatic hooks.

**Required or optional:** no hook is required to load or invoke this plugin's skills or commands. Any lifecycle hook supplied by a separately installed plugin belongs to that plugin and must be accounted for there.

**My audit assessment:** no automatic hook implementation needs justification in this plugin. This finding establishes the absence of registered hooks; it does not measure the cost or validate the behavior of the skill itself.

<!-- BEGIN: gnomatix-license-include -->
## License

**[Business Source License 1.1](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE)** (`BUSL-1.1`). The source is available, but this is not OSI open source.

**Commercial use is strictly prohibited without a paid commercial licensing / usage agreement with GNOMATIX.** Use by or for any government, government agency or charity is commercial use. Contact GNOMATIX first to arrange either of these:
- an ongoing support & development agreement
- a reasonable one-time usage fee, paid via [Buy Me a Coffee](https://www.buymeacoffee.com/gnomatix)

Both support continued development work on GNOMATIX projects. Contact: [`sales@gnomatix.com`](mailto:sales@gnomatix.com) or [LinkedIn](https://www.linkedin.com/company/gnomatix). General product support: [`support@gnomatix.com`](mailto:support@gnomatix.com).

The full terms, including the Additional Use Grant, the Change Date and the Change License, are in [`LICENSE`](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE).
<!-- END: gnomatix-license-include -->
