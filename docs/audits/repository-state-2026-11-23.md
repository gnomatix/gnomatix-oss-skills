# Repository state audit — 2026-11-23

Baseline: fetched Gitea main `6d155cded54806a0fee46e132c48536a04817f46`. These counts precede the hook-documentation changes.

## Unmerged branches

Five branches contain eight commits not reachable from main. All five are one commit behind the baseline. No branch was merged, deleted, or reset by this audit.

| Branch | Unique commits | Contents |
|---|---:|---|
| `bugfix/gctq-confirm-while-locked` | 2 | dcc99a3 goal-compliant-task-queue: same check-question fix in the React page; b9265d0 goal-compliant-task-queue: keep the check-question tick live while a page is locked |
| `bugfix/gctq-watch-self-event` | 1 | 17d4e43 goal-compliant-task-queue: ignore the watcher's event on its own pulls folder |
| `bugfix/hooks-without-dotenvx-and-no-beads` | 2 | 6c16764 spank-dario: activation no longer stores a beads memory; e132bec all-help-no-harm: run contract hooks without dotenvx; keep SessionStart output under 10,000 chars |
| `feature/ccp-auto-deny` | 2 | b46376a critical-control-points: auto-deny section steps one line each; VV procedure uses the plugin-relative test path; node unlocks clause trimmed (persistint-game-7lx6); 4115c7a critical-control-points: auto-deny events in auto mode (persistint-game-7lx6) |
| `feature/it-role-gpg-key` | 1 | 2b272d3 Add 1 git-crypt collaborator |

The hooks-without-dotenvx-and-no-beads branch is directly relevant to hook startup and activation writes. The task-queue branches address UI locking and a watcher reacting to its own output. The collaborator-key branch changes decryption access and needs separate review of its authorization; its presence does not establish that it should be merged.

## Already merged branch refs

- `bugfix/skill-bugs`
- `claude-cli/goal-compliant-task-queue`
- `claude-cli/skill-vv-test-platform`
- `feat/gnox-router`
- `fix/remove-contract-active-text`
- `fix/remove-window-title`
- `fix/statusline-heart-only`
- `satori-authors-words`
- `tos-review-and-skill-invocation`

These nine refs have no commits outside main at the baseline. Keeping a merged ref is not evidence of unfinished implementation.

## Native working copy and tracking

The inspected Windows checkout is four commits behind the fetched baseline, on main at `7ac3b23`, with one worktree and an untracked `desktop.ini`. Other historical clones and stale remote-tracking namespaces exist; they were not treated as independent unfinished work without unique commits.

The repository-local read-only Beads query returned zero records. The inspected central tracker returned 45 records: 14 open, two in progress, 29 closed. Open records include gnox backport work, live V&V, and asset review. Branch references to persistint-game issues show that this central query is not a complete cross-project task census. Tracker status alone does not prove work was abandoned.

## Duplication

See [citation-farm-audit duplication audit](../../plugins/citation-farm-audit/README.md#duplication-audit-2026-11-23). The standalone commands repeat procedures already represented by skills under cui-bono, and the OpenAlex helper copies are identical. Commit history establishes the move and later restoration, not authorization for reversing the move.

## Hook audit

See [hook inventory and methodology](hooks-2026-11-23.md) and each plugin README for execution, costs, optionality and necessity assessments.
