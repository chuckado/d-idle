---
id: TASK-74619
title: 'board20261216e: put zonepick on the board, after deathlog'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T16:36:00Z'
updated_date: '2026-12-16T17:03:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: low
ordinal: 68869000
result: "zonepick (TASK-74618) filed on the board with a dependency on deathlog (TASK-74611); board work, not verified live"
evidence: "tools/preflight-local.sh clean on agent/board-20261216e"
card: "board20261216e"
no_milestone: "board bookkeeping"
branch: agent/board-20261216e
lane: next
verified: U
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-bot filed it 2026-12-16; it waits on deathlog data. Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 zonepick (TASK-74618) is on main, depends on deathlog (TASK-74611)
<!-- AC:END -->
