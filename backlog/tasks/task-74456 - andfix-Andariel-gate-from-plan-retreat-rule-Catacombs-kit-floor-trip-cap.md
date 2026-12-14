---
id: TASK-74456
title: 'andfix: Andariel gate from plan, retreat rule, Catacombs kit floor, trip cap'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T16:31:00Z'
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
  - "internal/boss/run.go"
  - "internal/boss/encounter.go"
  - "internal/boss/decisionlog_test.go"
  - "cmd/d2bot/boss.go"
  - "internal/bot/goal.go"
  - "internal/bot/lifelog.go"
  - "internal/bot/questboard.go"
  - "internal/bot/triptrigger_test.go"
  - "docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md"
  - "backlog/tasks/task-74455 - andlog-Andariel-retreat-and-town-trip-decision-logging-loop-diagnosis.md"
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
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 P3 Andariel wall from the plan row
- [ ] #2 P1 retreat rule rows
- [ ] #3 P4 Catacombs kit floor
- [ ] #4 P2 town trip cap and gold floor
<!-- AC:END -->
