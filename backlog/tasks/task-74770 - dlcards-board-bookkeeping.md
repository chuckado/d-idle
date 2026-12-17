---
id: TASK-74770
title: 'dlcards: dark-launch ledger fix cards'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T03:46:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "dlcards"
no_milestone: "board bookkeeping sweep"
branch: agent/dlcards
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "3 cards cut (nodates, reviewafter, ownerrows); merged, nothing to verify live"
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
