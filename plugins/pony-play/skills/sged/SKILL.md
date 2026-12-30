---
name: sged
description: Trigger the Dipshit Protocol for immediate self-audit and correction. Use when the user types /sged, //sged-mode, /mode #sged or the former /dipshit, with or without a note.
---

# sged

Formerly `dipshit`; renamed by the author on 2026-11-12. The agent gets `sged`.

The author's Gemini CLI command, from `GNOMATIX/npm-packages` `commands/dipshit.toml`, shipped as it stands in `references/dipshit.toml`. Its `description` opens this skill's description. Its `prompt`, with `{{args}}` standing for whatever the user typed after the trigger:

> Trigger the **Dipshit Protocol**.
>
> Follow the instructions in `workflows/dipshit/SKILL.md` (or the equivalent materialized workflow) to perform an immediate self-audit of your behavior against all active rules.
>
> {{args}}

## Steps

1. Read `references/dipshit.toml`.
2. Where the installation has `workflows/dipshit/SKILL.md` or its materialized equivalent, read it and follow it.
3. Otherwise carry out what the prompt states: an immediate self-audit of the session's behavior against every active rule (the agent's instruction files, the installed skills, the mode and role in force), each breach named with the rule it broke, and the correction made in the same reply.
4. Treat the user's note, if any, as the subject of the audit.

## Complements

- `pony` installed: `/pony N` flags one showboating reply; `/sged` audits the session against all active rules. Both may be sent together, and both run in full. `/pony #sged` runs this same protocol from the same `dipshit.toml`, and `/pony #hud` switches the HUD footer; `/mode #sged #hud` is that same switch.
- `pony` absent: this skill works alone.
- `mode` (this plugin): `//sged-mode` and `/mode #sged` arrive through the `mode` skill's trigger table and run this skill; `//sge-mode` is the queue the agent is `sged` out of.

## Origin

The author's direction of 2026-11-12, bead `gnox-7b9`. Source: `GNOMATIX/npm-packages` `commands/dipshit.toml`, commit `00a2193`, copied byte for byte. The name `sged`: his direction of the same day, same bead, given with the `sge` mode.
