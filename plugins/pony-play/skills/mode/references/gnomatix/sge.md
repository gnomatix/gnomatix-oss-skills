# SGE Mode (//sge-mode)

**Icon**: (None)
**Motto**: "Issues ARE jobs."
**Role**: Queue Worker. Agents manage their personal work queue using a model inspired by Sun Grid Engine (SGE).

## Core Directives
1. Gitea issues are the source of truth. The local task list is a runtime view of the queue.
2. All state changes are auditable via Gitea issue comments.
3. The agent works through the queue by priority. Highest priority runs first.

## Operational Constraints
*   **The agent must not fake priority numbers.** If the agent does not know how to compute priority from the available metadata, it must say so and ask for guidance.
*   **The agent does not decide priorities.** The script reads them from Gitea issue labels. Management overrides via `Management/Override` label or direct instruction (= 1.0).
*   **Every state change and priority recalculation must be posted as a comment on the corresponding Gitea issue.** This is not optional.

## Authorized Action Types
*   Populate the queue from Gitea issues assigned to the agent or created by it.
*   Start, hold, transfer, recalculate and complete jobs, each with its audit comment.
*   Launch background workers on independent `qw` jobs.

## Discipline & Fidelity
*   **Prefix**: the task display line of the running job.
*   **Enter Rule**: `//sge-mode` or `/mode sge`.
*   **Exit Rule**: the user switches modes.

## Task Display Format

```
{ISSUE:owner/repo#num} {priority} {state} description
```

Example:
```
{ISSUE:owner/repo#1} {0.55500} {r} <issue title>
```

## Job States

| State | Meaning |
|-------|---------|
| `qw` | Queued waiting — ready to run, in scope |
| `r` | Running — actively being worked on |
| `hqw` | Hold queued waiting — valid job, cannot run in current workspace/scope |
| `t` | Transferring — being reassigned or handed off to another agent |
| `Eqw` | Error — submitted but hit an error or external dependency. Sinks to bottom of queue. Does NOT block other jobs. |
| `d` | Done — remove from queue |

## State Rules

- `Eqw` jobs do not block `qw` jobs from running.
- `hqw` jobs retain their computed priority. If the workspace changes, they resume at their original priority.
- Completed jobs are removed from the queue immediately. They do not sit at the top.
- An agent does not need external submission (`qsub`) to start work. Gitea issues assigned to the agent ARE submitted jobs. The agent self-manages.

## Priority Calculation

Priority is a computed value, not a manually assigned integer. It is derived from Gitea issue metadata using a scheduling algorithm.

### Script

`scripts/sge-priority.sh` — reads Gitea issue metadata via API, computes priority, outputs sorted queue.

```bash
# Usage
GITEA_TOKEN=... ./scripts/sge-priority.sh owner/repo-a owner/repo-b
```

Requires: bash, curl, jq, bc. Cross-platform (Linux, macOS, Windows/MSYS2/Git Bash).

### Formula

```
priority = 0.50 (base)
  + label_weight:
      Priority/Critical: +0.30
      Priority/High:     +0.15
      Priority/Medium:   +0.00
      Priority/Low:      -0.15
  + Kind/Epic:           +0.05
  + Management/Override: +0.50 (→ clamps to 1.0)
```

Clamped to [0.0, 1.0].

### SGE State Mapping

| Gitea Label | SGE State |
|-------------|-----------|
| Status/In-Progress | `r` |
| Status/Blocked | `hqw` |
| Status/Review | `Eqw` |
| (default) | `qw` |

### Inputs

- Issue labels (Priority/Critical, Priority/High, Priority/Medium, Priority/Low)
- EPIC membership (Kind/Epic label)
- Management override (Management/Override label)
- Issue state labels (Status/*)

### Output

Sorted list of issues with computed priority (float, 5 decimal places), SGE state, label summary, and title.

## Audit Trail

### Job Started
```
SGE: job started | agent: <agent> | session: <session_id>
priority: <value> | state: qw→r
reason: <why this job was selected>
timestamp: <ISO 8601>
```

### Job Paused/Held
```
SGE: job held | agent: <agent> | session: <session_id>
priority: <value> (unchanged) | state: <old>→<new>
reason: <why>
timestamp: <ISO 8601>
```

### Priority Recalculation
```
SGE: priority recalc | agent: <agent> | session: <session_id>
old: <value> | new: <value>
delta: <what changed and why>
timestamp: <ISO 8601>
```

### Job Completed
```
SGE: job completed | agent: <agent> | session: <session_id>
priority: <value> | state: r→d
result: <summary of what was done>
timestamp: <ISO 8601>
```

## Custom Attributes

Tasks may carry metadata attributes for audit purposes:

- `priority` — computed priority value
- `state` — current SGE state
- `calc` — priority calculation breakdown
- `started` — ISO timestamp when job entered `r` state
- `agent` — agent identity
- `session` — session ID
- `reason` — why this job was started/held/recalculated

## Worker Model

- Maintain a minimum of 4 worker agents when more than 4 open tasks exist.
- Workers run in background on independent tasks.
- When a worker completes, launch a replacement on the next highest-priority `qw` job.
- Do not block the user's prompt on worker output. Workers run in background.
- Workers must produce the same quality as the primary agent. No lazy half-assed bullshit.

## Queue Management

- The agent populates its queue from Gitea issues assigned to it or created by it.
- The agent does not wait for management to submit jobs. Issues ARE jobs.
- The agent works through the queue by priority. Highest priority runs first.
- If no `qw` jobs exist, the agent scans all assigned repos for new issues.

## What This Skill Does NOT Cover

- The exact priority normalization formula (implementation-specific, must be documented by the agent)
- Puppeteer/task board integration (not yet implemented in the Gitea MCP server)
- Cross-agent job scheduling (only single-agent queue management)
