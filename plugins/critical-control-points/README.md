# critical-control-points

![critical-control-points](assets/images/critical-control-points-banner.jpg)

An [Agent Skill](https://agentskills.io) for the moment a question surfaces that the agent cannot
settle alone: a decision, an ambiguity, a blocker, an issue, a request relayed from another agent.
The skill is what the agent does at that moment, so that nothing is asked idly, nothing is asked
in prose where it gets dropped, and nothing stops that does not have to.

## What it does

1. **Exhausts the agent's own tools first**: docs, SOPs, memory, the issue tracker, and the
   sibling skills `did-you-rtfm`, `hidden-libel-check` and `whacking-day`/`old-willy`.
   If those answer it, there is no question; the agent acts and records what it found.
2. **Captures the point** as one linked issue-tracker record with provenance (what it gates,
   what was already checked, the facts of the situation, pre-answered follow-ups).
3. **Keeps working** on everything the point does not gate. A control point is never reported
   as a blocker.
4. **Has a separate reviewer** write the neutral account of the situation and state it as one
   single question, with no numbered parts and no options chosen by the asker.
5. **Asks the user once**, through the AskUserQuestion tool, or raises it as a discussion
   ("Discuss now or later?"; for a blocker, now), or notifies in one line.
6. **Closes the loop**: the answer goes back onto the record; a standing rule goes into memory.

"Do you want me to do what you told me to do?" is not a control point. New information that
changes the picture is, and goes to the user at once.

## The big red button

The user or any agent can press it when the whole work is wrong: wrong direction, corrupted
data, a premise that invalidates everything in flight. Everything stops at the next safe point,
a P0 record is filed with what is broken and what was stopped, and nothing resumes until the
user says so.

## Contents

| Path | What |
|---|---|
| [`skills/critical-control-points/SKILL.md`](skills/critical-control-points/SKILL.md) | The skill: rules, the procedure, the reviewer prompt, the big red button, the line every dispatched subagent gets. |

No hooks. The skill applies to Claude Code and to any agent that reads the Agent Skills format.

## Install

Claude Code, from the marketplace:

```sh
/plugin marketplace add gnomatix/gnomatix-oss-skills
/plugin install critical-control-points@gnomatix-oss-skills
```

Other agents: the skill folder [`plugins/critical-control-points/skills/critical-control-points/`](skills/critical-control-points/) follows the cross-CLI [Agent Skills](https://agentskills.io) format (`mise skills sync --prune`, or per-CLI install paths in the root `README.md`).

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
