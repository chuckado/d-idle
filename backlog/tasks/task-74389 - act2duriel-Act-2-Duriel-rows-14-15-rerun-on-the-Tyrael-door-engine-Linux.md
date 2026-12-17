---
id: TASK-74389
title: 'act2duriel: Act 2 Duriel rows 14/15 rerun on the Tyrael-door engine (Linux)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T19:42:00Z'
labels:
  - bot
  - drill
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 68741000
card: "act2duriel"
branch: agent/act2-duriel
lane: next
verified: U
result: "Linux Tyrael-door binary 29e0d578, Paladin 11, CHEATED setup, writes after start 0, not verified live on game.exe. duriel.stepexec: place verb works (Duriel killed in 2 of 4 judged runs, Tyrael talked in 1), 1 of 4 GREEN, 1 BLOCKED setup flake. Sorceress seed 11 repeat 3 GREEN 3 of 3 (run 20261213-152824). drill.act2.duriel RED (hero died in tomb 66). Two bot fixes with offline tests (tomb levels count as the Canyon site; town portal hop for waypoint-only targets). Open: Lut Gholein start stall, tomb scan stall, Tyrael absent after kill on this binary; see docs/probes/act2-duriel-2026-12-13.md."
controls: TODO
owns:
  - "docs/probes/act2-duriel-2026-12-13.md"
  - "internal/task/act2.go"
  - "internal/task/act2tomb_test.go"
  - "internal/bot/goal.go"
  - "internal/nav/walk.go"
  - "internal/nav/nearwho_test.go"
  - "internal/bot/waypoints_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-15 19:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 duriel.stepexec Paladin 11 repeat 3 on the tyrael linux binary, run ids recorded
- [x] #2 drill.act2.duriel run on the same binary, verdict recorded with root cause if RED
- [x] #3 result line says CHEATED setup, writes after start 0
<!-- AC:END -->
