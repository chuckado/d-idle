---
id: TASK-74750
title: 'uidelivered: ui delivered-card check'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T03:14:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "uidelivered"
no_milestone: "board bookkeeping sweep"
branch: agent/board-uidelivered
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "10 checked, 0 fully delivered, 2 partial (69111 AC1, 69113 AC1-3 ticked), 8 genuinely open; merged, nothing to verify live"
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
