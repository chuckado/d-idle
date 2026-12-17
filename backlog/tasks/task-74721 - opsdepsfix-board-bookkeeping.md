---
id: TASK-74721
title: 'opsdepsfix: ops and ship board batch'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T02:42:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "opsdepsfix"
no_milestone: "board bookkeeping sweep"
branch: agent/board-opsdeps
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "2 deps set, 22 stale flagged; merged, nothing to verify live"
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
