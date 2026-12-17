---
id: TASK-74732
title: 'botstale: fully ticked lane-bot cards move to Verify'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T02:57:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "botstale"
no_milestone: "board bookkeeping sweep"
branch: agent/board-botstale
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "15 lane-bot cards moved to Verify; merged, nothing to verify live"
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
