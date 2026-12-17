---
id: TASK-14800
title: 'retwait14800: Return page lists chunks awaiting the hand-in tap'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T23:45:00Z'
updated_date: '2026-12-07T23:45:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 739000
card: "retwait14800"
wireframe: n/a
no_milestone: "follow-up of uiret2wait (TASK-14400)"
branch: agent/retwait14800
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
  - "backlog/tasks/task-14400 - uiret2wait-wire-ReturnConfig-Waiting-from-the-quest-board.md"
exclusive: []
contracts: []
evidence: "go vet + go test -p 1 ./internal/watch at nice 19 on the worker host via labrun; tools/uishots/retcheck.py"
result: "Stacked on agent/uiret2wait (#2428, itself on #2426): owns lists their files. WaitingFromBoard now lists an awaiting_handin chunk the player started (not RunView.Auto) as 'X is ready to hand in to NPC.' with a hand-in button; failed/blocked and the awaiting_choice link stay. Fixture tests on Paladin and Sorceress. Not run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a chunk awaiting the player's hand-in tap did not show under Waiting for you. Done when: non-auto awaiting_handin shows, auto does not, failed and choice still show.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 awaiting_handin non-auto listed with plain words and a hand-in button, auto not listed
- [x] #2 failed, awaiting_choice and empty cases kept; fixture tests on two builds
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
