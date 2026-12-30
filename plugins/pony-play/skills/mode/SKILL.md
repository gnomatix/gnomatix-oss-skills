---
name: mode
description: Switch the session into one of the author's interaction modes - office, coffee, work, grind, maintenance, desk, sge or sged - when the user types /mode with a mode name, or a double-slash trigger such as //office-mode, //office, //coffee-mode, //work-mode, //grind-mode, //maintenance-mode, //desk-mode, //sge-mode, //sged-mode, //ok-go or //grind-on. The mode text is the author's own, shipped intact under references/ and read fresh on every switch.
---

# mode

The modes are the author's, written by hand for Gemini CLI in 2026-01 and used in every session he started that year. This skill ships his files as they stand under `references/` and adds only what a different agent needs to follow them: which file to read, and what the Gemini-era tool and file names map to. The mode files are the specification. Nothing in this file restates or replaces them.

## Triggers

| The user types | Mode | File to read |
|---|---|---|
| `//office-mode`, `/mode office` | Office | `references/icanhazslaves/office.md` |
| `//office` | Office (DreamFS text) | `references/dreamfs/office.md` |
| `//coffee-mode`, `/mode coffee` | Coffee | `references/icanhazslaves/coffee.md` and `references/icanhazslaves/GEMINI.md.L172-174.md` |
| `//work-mode`, `/mode work` | Work | `references/icanhazslaves/work.md` |
| `//grind-mode`, `/mode grind` | Grind | `references/icanhazslaves/grind.md` |
| `//maintenance-mode`, `/mode maintenance` | Maintenance | `references/icanhazslaves/maintenance.md` |
| `//desk-mode`, `/mode desk` | Desk | `references/icanhazslaves/GEMINI.md.L172-174.md` and `references/icanhazslaves/GEMINI.md.L108-110.md` |
| `//sge-mode`, `/mode sge` | SGE | `references/gnomatix/sge.md` |
| `//sged-mode`, `/mode #sged`, `/mode sged` | sged (formerly dipshit) | the `sged` skill of this plugin, run in full |
| `/mode #sged #hud`, `/mode #sged #hud on`, `/mode #sged #hud off` | sged HUD switch | the HUD section of the `pony` skill (`/pony #hud`), run in full |
| `//ok-go`, `//grind-on` | leave Office | the transition section of the office file in force |

A leading `/mode`, a leading `//`, a `#` before the mode name, and a trailing `-mode` are all accepted. With no argument, or one not in the table, list the table and ask which mode.

## Steps

1. **Mode Switch Protocol.** On every switch, read the mode's file from `references/` with the file-reading tool, in full, before the first reply in that mode. Do this every time, including when the mode was used earlier in the session. The protocol is the author's and is in `references/icanhazslaves/GEMINI.md.L91-98.md`.
2. **Follow the file as written.** Its prefix, tone, constraints, permitted actions and exit conditions are the mode. Apply the compatibility table below to the names it uses, and change nothing else.
3. **Drift Protocol.** When confused or corrected while in a mode, re-read that mode's file before replying.
4. **Stay in the mode** until the user switches modes or uses the exit the mode file names.
5. A new mode is written from `references/icanhazslaves/template.md`.

## Compatibility

The mode files name Gemini CLI tools and files. Read each name as its equivalent in the running agent:

| In the mode files | Read as |
|---|---|
| `view_file` | the file-reading tool (Claude Code: Read) |
| `run_command`, `run_shell_command` | the shell tool (Claude Code: Bash) |
| `write_to_file`, `write_file` | the file-writing tool (Claude Code: Write) |
| `replace` | the file-editing tool (Claude Code: Edit) |
| `GEMINI.md` | the agent's instruction file (`CLAUDE.md`, `AGENTS.md`, `GEMINI.md`) |
| `docs/modes/<mode>.md` | `references/icanhazslaves/<mode>.md` in this skill |
| `task.md`, `user-directed-todo.md` | the installation's task tracker |
| "Gitea issue", "Gitea issues" | a record in the installation's task tracker |
| "Gitea Wiki", "Wiki-First" | the installation's knowledge base |
| Artifact View | a draft shown in the reply |

At GNOMATIX the task tracker is Beads (`bd`) and the knowledge base is the vault; Gitea issue trackers and wikis are legacy there under the vault-authority SOP. Another installation uses whatever its own standing instructions name. Where the installation's current SOPs and a tool-use line in a mode file differ, the current SOPs govern the tool use and the mode file governs the interaction.

## Complements

- `pony` installed: `/pony N` flags the disfavored persona; these modes are the favored ones. A `/pony` flag received in a mode is handled by that skill in full, and the mode stays in force afterwards.
- `pony` installed: `/mode #sged #hud` is `/pony #hud`: the same switch, the same state file, the same footer.
- `pony` absent: the modes work alone. `/mode #sged #hud` then reports in one line that the HUD ships with `pony`, with the install line `/plugin install pony@gnomatix-oss-skills`, and `/mode #sged` still runs the audit.
- `role` (this plugin): `//office @<role>` in the office file adopts the role through the `role` skill.

## Origin

The author's direction of 2026-11-12, bead `gnox-7b9`: port the Gemini CLI-era role, mode and fun-skill material into a plugin named `pony-play`, intact, with changes for compatibility only. Sources, copied byte for byte:

- `icanhazslaves` `docs/modes/{office,coffee,work,grind,maintenance,template}.md` and `GEMINI.md` lines 91-98, 108-110 and 172-174, commit `7974815`.
- `dreamfs` `docs/agent/modes/office.md`, commit `6e4baa6`.
- `GNOMATIX/npm-packages` `GEMINI.md` lines 62-72, commit `00a2193`.

The `sge` mode: the author's direction of 2026-11-12, same bead, to pull in the GNOMATIX documentation skill "SGE-Inspired Task Management" (`Skills/SGE_Task_Management`, DRAFT 0.1.0 of 2026-04-16, authority the author) as a mode. `references/gnomatix/sge.md` is that skill's text laid out on `template.md`; it is not a byte copy.
