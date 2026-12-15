---
id: TASK-71902
title: 'flakefix2: TestPersistentHoldsSlotAndClosesWhenIdle idle clock hook'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T03:36:00Z'
updated_date: '2026-12-15T21:14:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: medium
ordinal: 68715000
card: flakefix2
no_milestone: "gate flake fix"
branch: agent/flakefix
lane: next
verified: U
evidence: "merged via queue #3059 (commit c7403ca, 2026-12-12); not verified live"
owns:
  - "internal/viewport/stream.go"
  - "internal/viewport/viewport_test.go"
exclusive: []
contracts: []
result: "Root cause: test assumed the 50 ms idle window outlasts the first frame; a scheduler stall closed the session (11/200 failures plain under 20 busy loops on the worker host). Stream gets an unexported injectable clock; test drives idle with a fake clock. After: 0/200 plain and 0/200 -race. Not verified live (no game needed)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the gate retried this test; a scheduler stall longer than Idle (50 ms) between the first frame and the slot check closed the session (11 of 200 failures under load). Done when: idle expiry is driven by a fake clock.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 test drives idle expiry through a fake clock; 0 failures in -count=200 plain and -race under load
<!-- AC:END -->
