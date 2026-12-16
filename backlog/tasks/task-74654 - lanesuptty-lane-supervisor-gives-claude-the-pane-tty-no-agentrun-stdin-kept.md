---
id: TASK-74654
title: >-
  lanesuptty: lane supervisor gives claude the pane tty (no agentrun, stdin
  kept)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T18:05:00Z'
updated_date: '2026-12-16T18:47:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-23
dependencies: []
priority: high
ordinal: 68882000
card: "lanesuptty"
branch: agent/lanesuptty
lane: next
verified: U
owns:
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
  - "docs/process/lane-supervisor.md"
exclusive: []
contracts: []
result: "supervise.sh gives claude the pane tty (explicit <&0, no agentrun or setsid, own-pid TERM/KILL); pty test case fails without the passthrough; offline only, not run against the real app (owner re-runs the trial)"
evidence: "bash tools/lanes/supervise_test.sh ok; bash tools/agentrun_test.sh ok; removing the <&0 makes the pty case fail"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 supervise.sh launches claude with the pane tty as stdin, no setsid, stops it by its own pid
- [x] #2 supervise_test.sh has a pty case that fails without the stdin passthrough
- [x] #3 doc records the trial failure and the existing-space decision
<!-- AC:END -->
