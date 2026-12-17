---
id: TASK-2430
title: 'stage2: Koolo and SoloPlay research in the bot (restock visit, merc share, loop guard, manaidle, mercwhen)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-07 21:47'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-2251
  - TASK-2252
  - TASK-2253
  - TASK-2254
  - TASK-2256
priority: high
ordinal: 2430000
card: "stage2"
no_milestone: "owner priority 2026-12-05, coordinator picks the milestone"
branch: agent/stage2
lane: next
verified: U
partial: true
partial_reason: "the gate-cell arms need the lab (seeds registered, not run)"
owns:
  - "internal/boss"
  - "internal/merc"
  - "internal/resource"
  - "internal/bot/townloop.go"
  - "internal/bot/townstall_test.go"
  - "internal/bot/observe.go"
  - "internal/bot/runner.go"
  - "internal/bot/loop.go"
  - "internal/combat/mercfield.go"
  - "internal/env/tuning_boss.go"
  - "internal/env/tuning_bot.go"
  - "internal/env/tuning_merc.go"
  - "internal/env/tuning_resource.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/bossstage.go"
  - "cmd/d2bot/resource_test.go"
  - "data/darklaunch/merc.earlyHireLevel.json"
  - "data/seeds/heldout.d/stage2.json"
  - "docs/knobs.md"
evidence: "go test -p 1 ./internal/boss ./internal/merc ./internal/resource ./internal/env ./internal/combat; go test -run 'TownLoop|TownStall' ./internal/bot. Gate-cell no-regression arms NOT run (seeds registered in data/seeds/heldout.d/stage2.json)."
result: "ON: boss.restockVisit and boss.mercShare (Andariel rows: carry 4 + merc 4, one restock trip at the arrival portal, merc fed, back to the one stand point), resource idleBasicClvl 12 (early caster swings instead of waiting), bot.townLoopTrips 3. DARK: merc.earlyHireLevel (card mercwhen; our free-Rogue-after-Blood-Raven already is the Koolo first leg). Offline tests only, two classes (Paladin, Sorceress). NOT verified live; the 8-seed no-regression arms are not run. NOT done: manaidle leg 2 (item skill on an immune main element), townloopguard legs for an attack-step error and a never-cleared pause."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner priority 2026-12-05, implement the research cards TASK-2251, 2252, 2253, 2254, 2256. Done when: the rules are in code as data first, with two-class tests, and the no-regression arms are registered.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 restock visit and merc antidote share (data rows, knobs, tests Paladin and Sorceress)
- [x] #2 town loop guard, early caster basic attack, early hire knob (dark)
- [ ] #3 no-regression arms (8 fresh seeds per arm) run on the Paladin and Sorceress clvl 18 Andariel cell
<!-- AC:END -->
