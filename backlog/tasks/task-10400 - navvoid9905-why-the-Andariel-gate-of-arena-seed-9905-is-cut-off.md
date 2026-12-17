---
id: TASK-10400
title: 'navvoid9905: why the Andariel gate of Paladin arena seed 9905 is cut off'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T19:30:00Z'
updated_date: '2026-12-07T19:30:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 734200
card: "navvoid9905"
no_milestone: "follows navexec"
branch: agent/navvoid9905
lane: next
verified: U
owns:
  - "docs/probes/arena-seed-9905-void-2026-12-07.md"
  - "internal/nav/transition_test.go"
  - "internal/nav/testdata/transit"
evidence: "go test -p 1 ./internal/nav/ (offline); corpus 36 to 37 49 of 54, the 5 failures are the collector's warp pocket"
result: "Diagnosis: the 9905 run used the pre-executor ExitTo (legacy log lines, no obstacle-handler line), a door chain the old rule could not finish at Catacombs 3 to 4; not a map shape to register as void. Added fixtures for levels 35 to 37 (seeds 204, 207, 246) and TestCrossCatacombs3ToLairFromTheStairs (Paladin and Sorceress). NOT verified: the 9905 map itself (not recorded) and a rerun on a tree with navexec."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: slice A/B found Paladin arena seed 9905 void in both arms ("the Andariel gate is cut off"). Done when: the failing transition is named, the executor's handling checked offline, and a regression test pins the class.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The failing transition and the code path that ran are named from the job log
- [x] #2 Offline corpus and a two-build regression test cover Catacombs 3 to 4
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
