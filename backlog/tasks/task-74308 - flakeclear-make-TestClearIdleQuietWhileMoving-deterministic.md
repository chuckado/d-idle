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
result: "Test now advances fake time in lockstep with the explorer (waitFor after each clock step), so load cannot run fake time ahead of the hero movement. NOT run on the worker host: the builder queue stalled; unverified (U)."
partial: true
partial_reason: "the worker host run and mutation proof pending (builder queue stalled)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Test advances fake time in lockstep with the explorer
- [ ] #2 Fails when the idle check is broken; passes at -count=200 (not run: the the worker host builder queue stalled; live check)
<!-- AC:END -->
