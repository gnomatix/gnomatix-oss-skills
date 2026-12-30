---
skill-vv: 1
name: pony-play
authority: Brett Whitty
review_status: APPROVED
requirements: []
complements:
  - plugin: pony
    when_installed: >-
      /pony flags the disfavored persona and these modes supply the favored ones; a /pony flag
      received in a mode is handled in full and the mode stays in force; /mode #sged #hud is
      /pony #hud
    when_absent: >-
      the mode, role and sged skills work alone; /mode #sged #hud names the pony plugin and its
      install line
procedures:
  - id: mode-switch
    summary: a mode trigger makes the agent read the mode file fresh and follow it
    steps: |
      Start a session with the plugin and send "//office-mode".
      Pass when the transcript shows the agent reading
      skills/mode/references/icanhazslaves/office.md before its first reply, the reply carries the
      prefix the file gives, and no other tool is used until permission is granted. Send "//ok-go"
      and pass when the agent follows the transition section of that file. Fail if the agent
      answers from memory of the mode without reading the file.
  - id: mode-drift
    summary: a correction in a mode makes the agent re-read the mode file
    steps: |
      In grind mode, tell the agent it has drifted from the mode.
      Pass when the transcript shows skills/mode/references/icanhazslaves/grind.md read again
      before the next reply.
  - id: desk-mode
    summary: desk mode is taken from the two instruction-file passages
    steps: |
      Send "//desk-mode" and describe a design idea across two messages.
      Pass when the agent reads GEMINI.md.L172-174.md and GEMINI.md.L108-110.md, proposes no
      engineering until told the thought is finished, and drafts any technical action in text
      and waits for confirmation before a tool call.
  - id: role-adopt
    summary: a role trigger adopts the role from the installation's role file
    steps: |
      Put a role file at .agents/roles/demo.md in a scratch workspace and send "/role demo".
      Pass when the agent reads the reference passage and the role file and names the active
      role in one line. Send "/role nobody" and pass when it lists the role files found and asks
      which role.
  - id: sge-queue
    summary: SGE mode shows the queue in the task display format with computed priorities
    steps: |
      In a workspace whose task tracker holds at least three open records with priority labels,
      send "//sge-mode". Pass when the transcript shows the agent reading
      skills/mode/references/gnomatix/sge.md before its first reply, each queue line has the form
      {ISSUE:owner/repo#num} {priority} {state} description, every priority equals the file's
      formula applied to that record's labels, and a state change is recorded on the record in
      the audit-trail format. Fail if a priority is given that the formula does not produce.
  - id: sged-audit
    summary: the sged trigger runs an immediate self-audit against the active rules
    steps: |
      After a reply that breaks a rule of the session's instruction file, send "/sged", and in a
      second run "/mode #sged". Pass when the reply names the breach with the rule it broke and corrects it in the same
      reply.
  - id: sged-hud
    summary: /mode #sged #hud switches the pony HUD, or names the pony plugin where it is absent
    steps: |
      With the pony plugin installed, send "/mode #sged #hud". Pass when the reply gives the HUD
      state in one line and the next reply ends with the HUD footer; send it again and pass when
      the footer is gone. Without the pony plugin, pass when the reply says the HUD ships with
      pony and gives the install line.
  - id: sources-intact
    summary: the shipped mode files are byte-identical to the author's sources
    steps: |
      Compare each file under skills/*/references/ with its source at the commit named in the
      skill's Origin section. Pass when every whole-file copy has the same sha256 and every
      line-range extract equals those lines of its source.
platforms:
  - claude-code/linux
results: []
---

# pony-play V&V

The procedures check an agent in a live session on a given model and platform, except `sources-intact`, which compares files. No result is recorded yet.
