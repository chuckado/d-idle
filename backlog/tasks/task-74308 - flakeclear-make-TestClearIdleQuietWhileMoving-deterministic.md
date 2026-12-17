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
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 68719000
card: "flakeclear"
branch: agent/flakeclear
lane: next
verified: offline
evidence: "merged via queue #3093 (commit d529775, 2026-12-12); not verified live"
owns:
  - "internal/bot/failsafe_test.go"
  - "internal/bot/fakes_test.go"
exclusive: []
contracts: []
result: "The test now calls observe and stuckCheck synchronously (no goroutine, no wall clock) and asserts the watchdog fires after 21 idle seconds; rig.waitFor ceiling raised from 30 s to 3 min (the gate failures were that deadline expiring under load). Verified on the worker host: -count=200 pass, -cpu 1,2,8 -count=50 pass, mutation (no bump on movement) fails at step 20, whole ./internal/bot passes in 215 s."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Test drives the observer and watchdog synchronously on the fake clock
- [x] #2 Fails when the idle check is broken; passes at -count=200 and -cpu 1,2,8 -count=50
<!-- AC:END -->
