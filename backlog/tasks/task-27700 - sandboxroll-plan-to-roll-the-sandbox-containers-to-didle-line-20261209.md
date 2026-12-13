---
id: TASK-27700
title: >-
  sandboxroll: plan to roll the sandbox containers to didle-line-20261209
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T14:00:00Z'
updated_date: '2026-12-10T14:00:00Z'
labels:
  - docs
  - research
milestone: m-16
dependencies: []
priority: medium
ordinal: 4777000
branch: "agent/sandboxroll"
card: "sandboxroll"
owns:
  - "docs/process/sandbox-roll-2026-12-10.md"
exclusive: []
contracts: []
result: "Closed by owner chat 'all of them' 2026-12-12 (all criteria evidenced on main): Docs only plan: how the d2play sandboxes are built and run, the image swap to the shipped line (a176430d, e882f88bd), verification with cain.scroll.sandbox and D2D_BIN_SANDBOX, rollback, order, owner steps. Nothing rolled, no container touched. Read-only host reads (V in the doc)."
evidence: "docs/process/sandbox-roll-2026-12-10.md (100 lines, sections at lines 5,12,30,37); merge 6335aa094 'Merge agent/sandboxroll'"
verified: offline
closed_by: owner 2026-12-12 chat 'all of them'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Write the plan to roll the friend sandbox containers to the shipped engine line didle-line-20261209. Done when the doc exists with the steps, gates, rollback and owner steps.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/sandbox-roll-2026-12-10.md written with build, swap, verification, rollback, order and owner steps
<!-- AC:END -->
