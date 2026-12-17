---
id: TASK-74730
title: 'statusmoves: fully ticked ops and ship cards move to Verify'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T02:44:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "statusmoves"
no_milestone: "board bookkeeping sweep"
branch: agent/board-statusmoves
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "15 ops/ship cards plus ready-meter 220 moved to Verify; merged, nothing to verify live"
evidence: "python3 -I tools/backlog/check.py clean; tools/preflight-local.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: bookkeeping card so the card-only board branch passes cardstate. Done when: merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the batch is merged
<!-- AC:END -->
