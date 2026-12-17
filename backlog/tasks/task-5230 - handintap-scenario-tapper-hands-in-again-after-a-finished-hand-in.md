---
id: TASK-5230
title: 'handintap: scenario tapper hands in again after a finished hand-in'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-06T23:40:00Z'
updated_date: '2026-12-07T05:08:00Z'
labels:
  - ops
  - bug
  - merged-not-verified
  - lane-lab
dependencies: []
priority: high
ordinal: 734100
card: "handintap"
no_milestone: "harness fix found by the arm A stall diagnosis"
branch: agent/handintap
lane: next
verified: U
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "internal/scenario/taps.go"
evidence: "go test -p 1 ./cmd/d2scenario ./internal/scenario (new tests fail on the old code); job 20261206-225729-3dcf12-8cf1c8 taps.log and bot.log"
result: "Harness-only fix: the HTTP tapper and the scripted-taps engine treated the board's last hand-in view (kept after it ended, state done) as a dialogue in flight, so after the Den hand-in no later Hand in was ever tapped; arm A (Paladin seed 2600) left search_for_cain/report awaiting_handin 60 virtual min and the bot's stall watchdog ended the run. Now only running/confirming hold the tap. Offline tests only; not verified live yet (verification run handed to the coordinator). No build- or class-specific part."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: job 20261206-225729-3dcf12-8cf1c8 (fresh earned Paladin arm A, seed 2600) stalled at clvl 13: Search for Cain reached its report chunk (awaiting_handin, "Akara is waiting"), the bot stood in town waiting for the player's tap as designed (boardAwait), and the scenario tapper never tapped Hand in because `handIn` in GET /api/quests is the last hand-in even after it finished (the Den, state done). Done when: a finished/failed/blocked last hand-in no longer holds the Hand in tap in either tapper; a running/confirming one still does.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 HTTP tapper (cmd/d2scenario) taps Hand in when the last hand-in is done, failed or blocked; holds it while running or confirming (test)
- [x] #2 Scripted-taps engine (internal/scenario TapEngine) has the same rule (test)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
