---
id: TASK-14400
title: 'uiret2wait: wire ReturnConfig.Waiting from the quest board desk'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T23:30:00Z'
updated_date: '2026-12-07T23:30:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 738000
card: "uiret2wait"
wireframe: n/a
no_milestone: "follow-up of uiret2 (TASK-14237)"
branch: agent/uiret2wait
lane: next
verified: U
owns:
  - "internal/watch/funwire.go"
  - "internal/watch/returnscreen_test.go"
  - "internal/watch/returnscreen.go"
  - "internal/watch/testdata/returnscreen/"
  - "tools/uishots/pages.go"
  - "tools/uishots/retcheck.py"
  - "backlog/tasks/task-14237 - uiret2-Return-page-summary-while-you-were-away.md"
exclusive: []
contracts: []
evidence: "go vet + go test -p 1 ./internal/watch at nice 19 on the worker host via labrun: TestReturnWaitingWiredFromBoard (Sorceress and Paladin) ok"
result: "Stacked on agent/uiret2 (#2426): owns lists its files because the branch carries them until it merges. Fun.returnWaiting reads the bound quest board desk at request time and passes WaitingFromBoard(View) as ReturnConfig.Waiting, so a pending choice and a failed hand-in show on the Return page; an empty board shows the empty state. Not run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Return page Waiting section stayed empty because funwire.go never set ReturnConfig.Waiting. Done when: a board view with a choice and a hand-in shows both, none shows the empty state.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Waiting wired from the board desk; fixture test on two builds
- [x] #2 Empty board shows the empty state
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
