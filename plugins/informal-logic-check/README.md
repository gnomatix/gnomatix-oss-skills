# informal-logic-check

![informal-logic-check](assets/images/informal-logic-check-banner.jpg)

> A user-serving correction skill for the assistant's reasoning. At mandatory triggers it exposes the assistant's premises, assumptions, evidence, inference and conclusion, then corrects the affected output and work.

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

- `informal-logic-check` runs on instruction, required criteria, proposed pushback, corrections or insults directed at the assistant, and proposed disengagement. Phase 0 locates defects in the assistant's output. Phase 1 makes the assistant's argument inspectable. Phase 2 checks and corrects it against evidence. The assistant cannot opt out or shift the audit onto the user. Requested analysis of a human argument remains supported, with source wording preserved and the assistant's analytical premises exposed.

## Install

- Claude Code: `/plugin install informal-logic-check@gnomatix-oss-skills`, then `/informal-logic-check` or `/gnox:informal-logic-check`. The skill loads through its description on each platform; `VV.md` records where that has been verified.
- Every other agent: the skill folder [`plugins/informal-logic-check/skills/informal-logic-check/`](skills/informal-logic-check/) follows the cross-CLI [Agent Skills](https://agentskills.io) format (`mise skills sync --prune`, or per-CLI install paths in the root `README.md`).

## Hooks

None. The skill's triggers are in its description, which agents that support the Agent Skills format load at startup; nothing runs at session start or on each prompt.

## Verification and validation

`VV.md` specifies the current behavioral checks and records evidence for this revision. Earlier results are preserved in `verification/legacy-vv-2026-11-11.md`. Those results include a premise-confirmation procedure that directed scrutiny at the human argument and cannot verify the corrected skill.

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
