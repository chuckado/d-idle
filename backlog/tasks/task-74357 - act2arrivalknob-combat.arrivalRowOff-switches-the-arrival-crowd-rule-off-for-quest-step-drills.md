---
id: TASK-74357
title: >-
  act2arrivalknob: combat.arrivalRowOff switches the arrival crowd rule off for
  quest-step drills
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T01:03:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 68731000
card: "act2arrivalknob"
no_milestone: "drill knob"
branch: agent/act2fix2
lane: next
verified: U
evidence: "merged via queue #3153 (commit 9c10f43, 2026-12-13); not verified live"
owns:
  - "internal/env/tuning_combat.go"
  - "internal/combat/arrival.go"
  - "internal/combat/arrival_test.go"
  - "tools/provingground/scenarios/stepexec-act2chunks.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
result: "Verified in the lab (engine d2d rebase-20261208-e1c33aac, Tower, seed 11, CHEATED setup, writes after start 0): the arrival row was the blocker (runs 20261212-194622, 20261212-182812: crowd-abandon in Halls 2 and Claw Viper 1, area banned, step parked too_weak). New knob combat.arrivalRowOff (default 0, rule stays on) declared via D2SCEN_KNOBS=combat.arrivalRowOff=1,combat.chickenPct=10; with it and a stronger Sorceress kit (life 6000, mana 500, belt mana) drill.act2.cube.stepexec Sorceress is GREEN 2/2 (run 20261212-201240). Without the stronger kit the hero died in Halls 2 (mana 0): SURVIVAL. Bot default unchanged."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Runs 20261212-194622 and 20261212-182812: the arrival row (admission.json arrival) abandons the quest walk in Halls of the Dead 2 and Claw Viper Temple 1 and bans the area as too_weak, so the cube and amulet steps never run, even with crowdAbandonN/QuestN 0. No knob existed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Knob combat.arrivalRowOff (default 0 = rule on) switches the arrival crowd rule off; test red on old code
- [x] #2 drill.act2.cube.stepexec Sorceress and drill.act2.amulet Paladin rerun with the knob
<!-- AC:END -->
