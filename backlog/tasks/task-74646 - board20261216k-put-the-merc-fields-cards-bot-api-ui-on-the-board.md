---
id: TASK-74646
title: 'board20261216k: put the merc fields cards (bot, api, ui) on the board'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T17:49:00Z'
updated_date: '2026-12-16T18:04:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: low
ordinal: 68881000
result: "merc fields cards TASK-74643 (lane-bot), 74644 (lane-api), 74645 (lane-ui) on the board, chained; board work, not verified live"
evidence: "tools/preflight-local.sh clean on agent/board-20261216k"
card: "board20261216k"
no_milestone: "board bookkeeping"
branch: agent/board-20261216k
lane: next
verified: U
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-ui cut them 2026-12-16 after uimercwords found /api/merc sends no name, level or life. Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 mercfieldsbot, mercfieldsapi, mercfieldsui (TASK-74643 to 74645) are on main, chained bottom-up
<!-- AC:END -->
