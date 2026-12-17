---
id: TASK-2440
title: 'wiredeliv: call the Kolbot research deliverables (shrines, hammer spots, evasive mask, field stall rung)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-16
dependencies:
  - TASK-2028
  - TASK-2025
  - TASK-1910
  - TASK-2030
priority: high
ordinal: 2440000
card: "wiredeliv"
branch: agent/wiring
lane: now
evidence: docs/probes/wiring-2026-12.md
verified: U
partial: true
partial_reason: "shrines per game and the arena cells need lab runs (labs were busy at the time)"
result: "Wired and ON, offline tests only (U live): shrineStep walks to wells and the fixed health and mana shrines by shrinerules.json (reach, name map) and logs `shrine seen` and `shrine used`; hammer spots are wired by palskills (standSpot, Stand false), nothing added here; evademask: evasive walks carry input.WithEvasive and the navigator runs no town portal escape or mana refill inside them; one new field stall rung (walk home after 12 virtual minutes without progress) from fieldstallrungs.json; escapecc Necromancer Terror test. Shrines per game and the no-regression arena cells: see docs/probes/wiring-2026-12.md."
owns:
  - "internal/input/evasive.go"
  - "internal/nav/walk.go"
  - "internal/nav/teleport.go"
  - "internal/nav/evasive_test.go"
  - "internal/combat/evademask.go"
  - "internal/combat/evademask_test.go"
  - "internal/combat/fight.go"
  - "internal/combat/fighter.go"
  - "internal/combat/escapecc_test.go"
  - "internal/bot/shrine.go"
  - "internal/bot/shrinerules.json"
  - "internal/bot/shrinestep.go"
  - "internal/bot/shrinestep_test.go"
  - "internal/bot/fieldstall.go"
  - "internal/bot/fieldstall_test.go"
  - "internal/bot/fieldstallrungs.json"
  - "internal/bot/goal.go"
  - "internal/bot/loop.go"
  - "internal/bot/runner.go"
  - "data/seeds/heldout.d/wiring.json"
  - "docs/probes/wiring-2026-12.md"
exclusive: []
contracts: []
updated_date: '2026-12-07 21:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner priority 2026-12-05: several Kolbot deliverables landed as data or a chooser with nothing calling them. Wire them (shrinewell 2028, hammerspot 1910, evademask 2025, escapecc 2030 check, a no-progress ladder rung) and run the Andariel no-regression cells.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 shrine rule table is called from the sweep (shrineStep), logs seen and used, two-class test
- [x] #2 hammer spots: wired by palskills (standSpot); not duplicated here
- [x] #3 evasive walks run no town portal escape or refill, two-class test
- [x] #4 field stall rung as data with logging, two-class test
- [x] #5 escapecc Terror row and boss rule tested
- [ ] #6 no-regression cells (Paladin and Sorceress clvl 18 Andariel, 8 seeds per arm, A/A) run and judged
- [ ] #7 shrines per game measured in a lab log (needs a live or lab run)
<!-- AC:END -->
