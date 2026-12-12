---
id: TASK-74308
title: 'flakeclear: make TestClearIdleQuietWhileMoving deterministic'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T14:04:00Z'
labels:
  - bot
  - bug
milestone: m-21
dependencies: []
priority: medium
ordinal: 68719000
card: "flakeclear"
branch: agent/flakeclear
lane: next
verified: U
owns:
  - "internal/bot/failsafe_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Test advances fake time in lockstep with the explorer
- [ ] #2 Fails when the idle check is broken; passes at -count=200
<!-- AC:END -->
