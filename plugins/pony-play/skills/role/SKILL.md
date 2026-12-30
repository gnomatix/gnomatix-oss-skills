---
name: role
description: Adopt an organizational role in the main session when the user types /role with a role name, //org-roles/ followed by a role name, or //office @ followed by a role name. The session itself becomes the role, as the author's Gemini CLI org-roles commands did. Role definitions are supplied by the installation.
---

# role

The author's organizational role adoption, from the DreamFS agent instructions, shipped as it stands in `references/dreamfs-GEMINI.md.L75-80.md`. That passage is the specification. This skill adds only where an installation keeps its role files.

## Triggers

`/role <name>`, `//org-roles/<name>`, and `//office @<name>` (Office mode with the role adopted). A leading `@` and an organization scope are accepted: `/role it`, `/role @it` and `/role @org:it` name the same role.

## Where role files are found

Role definitions belong to the organization that uses them and are not part of this plugin. Look in this order and use the first that exists:

1. `.agents/roles/<name>.md` in the workspace.
2. `~/.config/pony-play/roles/<name>.md` (`$XDG_CONFIG_HOME` when set).
3. A `roles/<name>.md` beside an installed user-level `role` skill.

## Steps

1. Read `references/dreamfs-GEMINI.md.L75-80.md`.
2. Find the role file for the argument and read it in full, together with every source it names.
3. Adopt the role with the highest priority, as the passage states, and say in one line which role is now active.
4. With no argument, or a role with no file, list the role files found and ask which role.
5. When corrected about the role, re-read its file before replying.

## Complements

- `mode` (this plugin): `//office @<role>` enters Office mode in the role.
- An installation's own user-level `role` skill takes precedence over this one where both exist.

## Origin

The author's direction of 2026-11-12, bead `gnox-7b9`. Source: `dreamfs` `GEMINI.md` lines 75-80, commit `6e4baa6`, copied byte for byte.
