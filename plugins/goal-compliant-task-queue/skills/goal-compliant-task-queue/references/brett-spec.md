# Goal-Compliant Task Queue — Architectural Specification (A1–A81)

Authoritative architectural and operational requirements authored by Brett Whitty (`2026-11-05` – `2026-11-06`). Requirement identifiers `1.`–`81.` (`A1`–`A81`) and the core operational invariants below anchor all traceability across `SKILL.md`, `docs/system-design.md`, and `tests/`.

## A. Requirements Specification (2026-11-05 – 2026-11-06)

### Questions and the task queue

1. User questions are tracked in the active session task queue via the session task tool, never created immediately as Beads issues.
2. Each user question remains an active session task until the agent asks directly — only at an appropriate time when supported by evidence that the question is answered — `"Have I sufficiently responded to your question?"`. Only after the user replies `"yes"` is a Beads issue created (set to active/`in_progress`) to record the question, followed by work logging, memory capture, and a completeness review; if any follow-up or clarification remains, the agent immediately returns to discussion with the user and keeps the question active or opens a follow-up question task.
3. The session task must remain open while the user is answering; never close it prematurely.
4. Only genuine user questions enter the question task queue. Routine operational instructions are executed directly rather than cluttering the question queue.
5. Task subjects must be concise, descriptive, Jira-grade summaries of what the question is about — never raw copies of the user's prompt text (the user's original question text is stored in the description/Section 1).
6. Do not allow multiple open questions to accumulate without first verifying whether earlier ready questions have been answered; resolve ready questions promptly before letting the queue grow.
7. Durable tracker records (Beads issues, archive records) are created strictly **after** a question is resolved by user confirmation, never before.

### The working document (one per open question)

8. Maintain a visible Markdown-styled working artifact in the UI pane where the user can inspect how the agent is tracking, investigating, and planning a complete response to each prompt.
9. The agent has zero authority to check confirmation boxes independently. Every section must include a dedicated ```` ```USER COMMENT``` ```` editable block for user corrections and remarks, a `#FULL CONTEXT` block for related background information, and a `#SUPPORTING MATERIALS` block supporting URIs, file paths, and links.
10. Every item in the working document provides an editable user comments block.
11. The working document serves as the shared task and work log for an open issue. Before asking the user for input or authorization, instantiate and publish the working document with all supporting evidence needed to answer; discussion continues after the user responds, and the user's response updates the working document.
12. Asking the user should require thorough upfront preparation by the agent rather than imposing cognitive overhead on the user, while preserving the requirement to request authorization for work outside already-authorized Beads scope.
13. This staging gate triages what enters Beads and prevents premature, noisy, or unauthorized tracker entries.
14. Maintain strictly one working document per open question, organized with clear sections and supporting materials, and linked directly from its corresponding session task item.
15. Include clickable links to related Beads issues, vault documents, and reference files; prefer descriptive emoji link icons over raw IDs (unless an ID is short and self-explanatory) and attach hover titles wherever supported.
16. Questions that resolve themselves during investigation (such as a previously blocked dependency or tool issue that the agent resolves) must still receive a plain resolution summary recorded directly in the working document so the user can review it.
17. Provide a tabbed panel display for open question and issue tracking inside the CLI plugin UI whenever actionable investigation is underway, without requiring the user to memorize a slash command (though a convenience slash command may be provided).
18. Keep the panel display and hub synchronized after every state change so the user's view is never stale.

### Own errors

19. When an agent authors inaccurate, harmful, or misrepresenting content under the user's byline, the agent is responsible for correcting it proactively, non-destructively, and in support of the user.
20. Never silently hide or rewrite an agent-authored defect behind the user's back; begin with a direct acknowledgment naming the violated contract, skill, or system instruction.
21. Follow the acknowledgment by stating the proposed remediation, how recurrence will be prevented, which existing rules or skills failed to prevent the error and why, and an honest accounting of the logs and full user intent reviewed. Apply a limited-scope, non-destructive, rollback-safe fix (asking confirmation only for rollback options), and when public surfaces such as GitHub are affected, provide an immediate, actionable, safe cleanup plan.

### Purpose of the system

22. Include an intake triage control point upon receipt of every prompt that routes prompts to the appropriate processing, logging, documentation, and review pathways (`P-20261105`, 23:22).
23. Treat this workflow as a practical agentic infrastructure prototype supporting the upstream `gino` / `gnobot` / `enkente` intake stack (`P-20261105-002`).
24. Design the infrastructure to support both an effective human-agent "bionic pair" and broader multi-role "bionic team" workflows (`P-20261105-003`).
25. Optimize for asynchronous collaboration with minimal information loss in the Shannon Information Theory sense — preventing signal degradation, lossy compression, and dropped context (`P-20261105-004`, `005`, `006`).
26. Establish a high-fidelity natural-language information exchange pathway dedicated to human-directed goal achievement (`P-20261105-008`).
27. All work derives from human instruction; achieving the objective requires systematic information capture and durable knowledge retention (`P-20261105-009`).
28. Pursue clarity of instructions, purpose, and action alongside full traceability, auditability, control points, planned metrics, stage gates, and checkpoints so production outputs never yield unintended or unusable artifacts (`P-20261105-012-5151`).
29. Achieve reliability through controlled experiments, empirical measurement, and atomic, component-driven task design (`P-20261105-013-5151`).
30. Do not use Gitea issue trackers or wikis as authoritative issue tracking (`P-20261105-014-5151`); per the vault `AGENTS.md` and `SOP_Vault_Authority_and_Gitea_Migration_Notice`, Beads and the Obsidian vault are authoritative.
31. Support both web-based UI artifacts (hub and per-question documents in `claude.ai`) and the equivalent local tabbed panel display in Claude Code from one shared state (`2026-11-05 23:56 UTC`).
32. Provide a working-document action button that submits the user's ticks and comments (or a structured JSON update payload) back to the active session, paired with a lightweight local update-notification mechanism.
33. Support role-delegated watcher agents that can monitor working documents and message the parent session asynchronously.
34. Include structured YAML frontmatter (author, watching roles, lifecycle metadata — analogous to an issue ticket) so scheduled or event-driven agents can monitor documents cleanly.
35. Support synchronizing archived or staged documents to shared Google Drive folders so external workspace agents (including Gemini workspace agents) can participate in downstream workflows.
36. Enable downstream presentation and brainstorming workflows from curated working-document bundles (slides, whiteboards, Notebook briefings, Synology Chat review meetings, and multimedia summaries).
37. Keep shared folder staging clean enough that external presentation agents can be wired in via a concise master prompt (`2026-11-06 00:09 UTC`).
38. Organize agent-driven review processes around shared staging folders (e.g., stage-gate review meetings) governed by authoritative vault SOPs defining required materials for bionic teams (`00:11`).
39. Link project SOPs to PM office governance SOPs, QA/QC and Compliance validation gates (under PD & RD) that accession verified assets into production staging/archives tied to projects and org-roles, and IT handler SOPs that ingest accessioned dataset types via structured namespaced strings such as `rd:stage-gate-meeting:source-materials:0001` (`00:15`).
40. For Google Drive integrations, route watched submissions through a standardized `[org]-data-incoming` intake directory (`00:15`).
41. Record these intake conventions as evolving draft specifications aligned with existing organizational standards, recognizing that userspace data-staging automation will later be unified under `dreamfs` (`00:16–00:17`).
42. Enforce cross-platform-safe, URL-safe naming for directories and paths: all lowercase with zero space characters (`00:18`).
43. Maintain (under IT ownership) an organization-wide glossary of canonical shortnames and keywords for compact contexts (`00:19`).
44. Distinguish canonical shortnames precisely — e.g., `org` vs. `organization`, and `gnox` vs. `gnomatix` strictly when referring to the combined GNOMATIX umbrella of activities and entities (`GNPNG`, `gnox.ca`, `dataglut.org`, etc.) (`00:20`).
45. Recognize `gnox.ca` as the catch-all short domain registered to route primary GNOMATIX web properties and namespaces (`00:20`).
46. Guard against overloaded terminology by ensuring namespace context is always explicit and unambiguous (`00:21`).
47. Support canonical syntactic notation forms `[SCOPE]{term...}`, `SCOPE:term`, and `'SCOPE-term'` for unmistakable scoping (`00:22`).
48. Because filesystem names default to lowercase, uppercase `SCOPE` prefixes signal deliberate syntactic scope when used (`00:23`).
49. Preserve the asynchronous design: avoid synchronous prompt/tool-interception hooks or heavy polling loops that introduce unnecessary compute overhead; prefer lightweight event-driven notification back to the parent session (`00:24–00:25`).
50. Lowercase remains preferred for everyday authoring; uppercase scope notation is optional for maximum visual clarity rather than mandatory (`00:27`).
51. Within filesystem SOPs, all-lowercase naming remains the prevailing rule for cross-platform safety (`00:27–00:28`).
52. Use `dreamfs` as the extensible cross-platform metadata layer for rich tagging and annotations that can propagate to external storage such as Google Drive (`00:28–00:29`).
53. Track the stage-gate briefing prototype under a dedicated Beads EPIC (`gnox-xwb`, `00:31`), maintaining a draft stage-gate review bundle with presentation-ready source materials, Notebook prompts, and a master prompt for scheduled presentation runs in Synology Chat screen-share sessions (`00:33`).
54. Enable interactive Q&A against the presented stage-gate review materials during collaborative review sessions (`00:33–00:34`).
55. Append `📄` and the published working-document URL to every open question's session task name once published (`00:41`).
56. When operating in a local CLI session on the user's machine, use filesystem watching (`fs.watch`) to pick up local artifact updates reliably rather than relying solely on cloud UI callbacks (`00:42–00:44`).
57. Support running the lightweight watcher under a simple process manager such as `pm2`, delivering update notices back to the active session via its local messaging socket / CLI notification mechanism (`00:45`).
58. When the plugin is active, run a `pm2`-managed watcher over the state/artifact directories for prefixed working-document changes, debouncing notifications so edits settle cleanly. Pressing "Send my updates to Claude" writes a lock (`review/_lock`) rendering the document read-only until the agent reviews, pulls updates, and unlocks it; once resolved, the document transitions to a read-only archived work log (`00:50`).
59. Treat resolved work-log archives as high-value decision and clarification records feeding the upstream `gino` / `gnobot` / `enkente` knowledgebase (`00:51`).
60. Keep local copies of all working files and remote review pulls on the user's own filesystem by default; local terminal workflows must never depend solely on ephemeral cloud sandboxes (`00:51–00:52`).
61. Even when companion UI views render in a web sandbox, the active agent runs on the user's local machine over local files, and all non-ephemeral work product belongs to the user (`00:53–00:54`).
62. Stage every working document, store pull, and archive to the local filesystem automatically by default (`00:54–00:55`).
63. Prevent silent loss of session work product from remote-control disconnects or cloud-side session eviction by persisting durable local state (`00:55–00:56`).
64. Prioritize local file staging, append-only event logs (`events.jsonl`), and rolling snapshots as core data-integrity functionality (`00:56–00:57`).
65. Preserve continuous local JSONL session/event logs on the user's machine without silent gaps or unexplained log disappearance within a single logical working session (`00:57–00:58`).
66. Never dismiss missing logs or resist log recovery; log retention defaults and recovery mechanisms must remain transparent and user-controlled (`00:59`).
67. Treat log cleanup strictly as opt-in (compatible with long retention windows and local ZFS snapshotting), and preserve logical continuity across compactions or restarts within an ongoing work stream (`01:00–01:02`).
68. Maintain complete local audit logs rather than assuming external API log servers are accessible or sufficient (`01:02`).
69. Distinguish open questions requiring user clarification from standalone Beads work tickets; keep the question queue groomed rather than letting actionable tickets stall unreviewed (`01:04–01:05`).
70. Confirm explicitly with the user before closing, dismissing, or converting queued check items; bypassing confirmation violates the stage gate preventing invalid Beads tasks (`01:05–01:06`).
71. Explicitly evaluate queued items against the question: `"Are they questions or are they tasks?"` (`01:06–01:07`).
72. Queue classification reviews are proposals without implicit authorization; never reclassify, close, or drop pending check questions unilaterally (`01:07`).
73. Codify an explicit end-of-life (EOL) procedure in the skill for check questions so resolved or ready questions never linger indefinitely (`01:07–01:08`).
74. Prevent runaway open-question lists from obscuring active chat replies; every completion still requires explicit user verification and grants no implicit permission for unauthorized actions (`01:08–01:09`).
75. Take direct accountability for keeping drafts, docs, and active goals synchronized with the specification rather than delegating unverified work to background workers or letting active session goals drift (`01:09–01:12`).
76. Never use synchronous `AskUserQuestion` quiz dialogs for the check question; the entire working-document and check-question protocol is asynchronous by design (`2026-11-06 01:13–01:14`).
77. When a queued user question highlights an implementation detail or solution direction, engage the user actively in plain conversation in chat rather than letting it stagnate in a queue or issuing a synchronous quiz modal (`01:14–01:15`).
78. Maintain a clear concept of the `"next pending"` question (oldest open item) and proactively surface it at the end of replies rather than leaving it unaddressed (`01:17`).
79. Process open questions sequentially — one at a time, oldest first — rather than letting the list expand unbounded or jumping out of order (`01:21–01:22`).
80. Always refer to queued questions by their descriptive subject rather than by numeric index, since the user's UI list does not display item numbers (`01:23`).
81. The agent's core value-add is clear, substantive natural-language engineering communication paired with reliable deterministic tooling (`01:35`).

## Core operational invariants

- **Authorized workflows stay active:** The model stays focused on direct interaction with the user while actively applying all workflows, skills, and subagent procedures the user has already authorized.
- **Zero prompt or tool-interception hooks (`2026-11-05 23:45`):** Do not install hooks that intercept user prompts, tool calls, or stop events. Only passive UI registration (such as the local pane mod) is permitted.
- **Optional background curator subagent:** Beads and worklog auditing may be delegated to an optional background subagent (`task-queue-curator`) that reviews the transcript, curates records, and flags drift to the main agent.
- **Deterministic software for programmatic work (`2026-11-05 23:46`):** Programmatic state transitions, file writes, locking, snapshots, and Beads record creation are performed by tested, deterministic software (`worklog` CLI and MCP server); the agent focuses on human-level judgment and clear conversation.
