---
id: TASK-2490
title: 'launchstopfix: heartbeat retries deleting the stop request on Windows'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-06T14:00:00Z'
updated_date: '2026-12-06T14:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ship
dependencies: []
priority: medium
ordinal: 735000
card: "launchstopfix"
no_milestone: "flaky test fix"
branch: agent/launchstopfix
lane: next
verified: U
owns:
  - "cmd/didlebundle/main.go"
evidence: "go vet and go test -p 1 ./cmd/didlebundle ./internal/didleupdate ok on the worker host; TestStatusStopLifecycleEndToEnd -count=20 ok (Linux; Windows failure not reproducible here)"
result: "Fixes the flaky TestStatusStopLifecycleEndToEnd failure 'stop.request left behind' (Windows CI run 47656128485, attempt 1): the launcher heartbeat deleted stop.request while didle stop still had it open, Windows refused, the error was ignored and the file stayed. The delete now goes through retrySharing like state.json. NOT verified on Windows (cannot reproduce on Linux); no test change, no timing weakened."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the heartbeat ignored a failed os.Remove of stop.request (sharing violation on Windows). Done when: the delete retries.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 heartbeat removes stop.request through retrySharing
- [x] #2 didlebundle and didleupdate tests pass, lifecycle test stable at -count=20
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
