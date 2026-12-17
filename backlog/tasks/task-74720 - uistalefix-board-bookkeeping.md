---
id: TASK-74720
title: 'uistalefix: ui cards with every box ticked move to Verify'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T02:40:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "uistalefix"
no_milestone: "board bookkeeping sweep"
branch: agent/board-uistale
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "8 ui cards Proposed to Verify; merged, nothing to verify live"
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
