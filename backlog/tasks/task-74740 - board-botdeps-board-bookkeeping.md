---
id: TASK-74740
title: 'board-botdeps: lane-bot dependencies and flags'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T02:51:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "board-botdeps"
no_milestone: "board bookkeeping sweep"
branch: agent/board-botdeps
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "linked 13 cards (20 dependency edges added), flagged 48 in the report (card-only; no status changed); merged, nothing to verify live"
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
