---
id: TASK-74655
title: 'lanesupreset: supervise.sh reset clears the launch counter and stale state'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T18:29:00Z'
updated_date: '2026-12-16T18:53:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: high
ordinal: 68887000
card: "lanesupreset"
branch: agent/lanesupreset
lane: next
verified: U
owns:
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
  - "docs/process/lane-supervisor.md"
exclusive: []
contracts: []
result: "supervise.sh reset added (clears counter and stale pid/stop/restart files, refuses while the loop runs, handoff line); STOPPED text names it; offline test only, not run against the real app"
evidence: "bash tools/lanes/supervise_test.sh ok"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 supervise.sh reset clears launches, stale pid and stop state, refuses while alive, logs a handoff line
- [x] #2 STOPPED text names reset; test covers both
- [x] #3 doc mentions reset
<!-- AC:END -->
