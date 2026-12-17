---
id: TASK-6520
title: 'stopstartunpark: a player Start lifts the task executor block'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T12:30:00Z'
updated_date: '2026-12-07T12:30:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 6520000
card: "stopstartunpark"
no_milestone: "earned-path failure fix"
branch: agent/stopstartunpark
lane: next
ship: on
verified: U
owns:
  - "internal/questboard/exec.go"
  - "internal/questboard/try.go"
  - "internal/questboard/stopstart_test.go"
evidence: "go test -p 1 ./internal/questboard on the worker host (Paladin and Sorceress, machine on and legacy); the new test fails without the fix"
result: "Board Start (and Try anyway) now lifts the task executor's block of the chunk's group, like Retry and the board's own park retry already did. Before, after Stop and then Start, the first slice parked the chunk again with the old reason and ran nothing. Earned Paladin seed 2602 (job 20261207-025828-37a37b-47b8c1) used up all 8 tapper stops on Andariel in 3 wall minutes and never tried her again. Class-agnostic, nothing build-specific. Not verified live (offline tests only)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: job 20261207-025828-37a37b-47b8c1 (arm A, Paladin, seed 2602) parked Andariel because "to-catacombs ran 12 times with nothing after it": 12 boss runs were cut short by safety chicken or a due town trip. Each later Start tap from the campaign tapper parked again within a second with that same reason. The task executor's group block survived the Stop, and only Retry and the board's own park retry lifted it. The tapper used up its 8 stops and skipped the boss until the 4000 game-minute cap. Done when: a player Start or Try anyway after a Stop runs the chunk fresh. Tests cover Paladin and Sorceress, with the machine on and on the legacy board.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 AcceptRuns and AcceptTry unpark the executor group of the chunks they start (unparkRefs)
- [x] #2 Test: Stop then Start of an executor-parked chunk runs a slice and does not re-park with the stale reason; contrast test without an unparker still re-parks
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
