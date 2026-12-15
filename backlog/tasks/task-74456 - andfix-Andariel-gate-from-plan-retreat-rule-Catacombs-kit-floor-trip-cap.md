---
id: TASK-74456
title: 'andfix: Andariel gate from plan, retreat rule, Catacombs kit floor, trip cap'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T16:31:00Z'
updated_date: '2026-12-15T22:35:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 68763000
card: "andfix"
no_milestone: "overnight baseline follow-up"
branch: agent/andfix
lane: next
ship: dark
verified: U
evidence: "merged via queue #3263 (commit 5143b52, 2026-12-14); not verified live"
result: "P3 knob boss.andarielGateFromPlan (dark, 0): the Andariel wall also wants the class actgates.json row. P1 (data, on): Andariel rows drink at 60, retreat at 45 or under 60 with no potion, no crowd line above 50. P4 knob route.catacombsMinHealing (dark, 0): no entry to areas 33 to 37 below N healing potions, no relax. P2 knob town.tripMaxPerHour (dark, 0): routine potion trips capped per game hour. Offline unit tests only, not verified live. Release pin bump (owner decision 2026-12-14): config hash 8d39e0c57491 -> d7bdc011c09b in release/gates.json, tools/night-precheck.sh, tools/night-precheck_test.sh."
owns:
  - "internal/bot/andarielfloor.go"
  - "internal/bot/andplan_test.go"
  - "internal/bot/actgate.go"
  - "internal/bot/task.go"
  - "internal/bot/routeguard.go"
  - "internal/env/tuning_boss.go"
  - "internal/plandata/actgates.go"
  - "internal/task/world.go"
  - "internal/task/gate.go"
  - "internal/task/gate_test.go"
  - "data/darklaunch/boss.andarielGateFromPlan.json"
  - "internal/boss/encounter.go"
  - "release/gates.json"
  - "tools/night-precheck.sh"
  - "tools/night-precheck_test.sh"
  - "internal/bot/goal.go"
  - "internal/boss/encounters.json"
  - "internal/bot/observe.go"
  - "internal/bot/tripcap.go"
  - "internal/env/tuning_town.go"
  - "data/darklaunch/town.tripMaxPerHour.json"
  - "internal/boss/lines_test.go"
  - "internal/boss/yield_test.go"
  - "internal/boss/encounter_test.go"
  - "internal/env/tuning_route.go"
  - "internal/task/route.go"
  - "data/darklaunch/route.catacombsMinHealing.json"
exclusive: []
contracts: []
knob:
  - "boss.andarielGateFromPlan"
  - "route.catacombsMinHealing"
  - "town.tripMaxPerHour"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Four approved proposals of docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md, one commit each (P3, P1, P4, P2) so each can be dropped alone. Done when the tests pass and the owner decides on the dark knobs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 P3 Andariel wall from the plan row
- [x] #2 P1 retreat rule rows
- [x] #3 P4 Catacombs kit floor
- [x] #4 P2 town trip cap (the gold floor already exists in the policy, pinned by a test)
<!-- AC:END -->
