---
id: TASK-74762
title: 'apiverify5: api Verify batch 5'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T03:34:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "apiverify5"
no_milestone: "board bookkeeping sweep"
branch: agent/api-verify-20261217e
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "8 card texts fixed from the card scan; merged, nothing to verify live"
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
