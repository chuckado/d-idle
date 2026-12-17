---
id: TASK-1902
title: 'flatwatch: bounded retreat and a watchdog that cannot nest inside the fight (SoloLeveling idea)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 761000
card: "flatwatch"
no_milestone: "follows sololeveling research"
branch: agent/flatwatch
lane: later
verified: U
result: "merged, not verified live. Delivered by nestfight/pinfirst (cards 1891, 1892) in internal/combat/nest.go rather than the owns paths of this card: a retreat walk never yields and runs under a combat.crowdStepSec deadline, a failed retreat blocks the next for combat.crowdFailSec (a fake mover that never moves), a fight starting inside a fight or retreat walk is refused (depth capped), first swing within 3 s. Paladin and Sorceress. The pinned-time drop on a real run is not measured."
evidence: "internal/combat/nestguard_test.go TestRetreatWalkDoesNotNestAFight (max nested walks <= 1, zero yields, first attack within 3 s), TestFailedRetreatCountsAtOnce, TestNestedFightDepthIsBounded; nest.go on main"
owns:
  - "internal/combat/retreatbudget.go"
  - "internal/combat/retreatbudget_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: in SoloLeveling the attack function never leaves; the potion, chicken and town portal logic runs in separate threads (Tools/ToolsThread.js, TownChicken.js) and Dodge exists only for ranged classes, so a retreat cannot nest inside a fight (docs/research/sololeveling-deep-read-2026-12-05.md section 2.4). Our Neo incident was a retreat walk nesting fights (docs/probes/neo-incident-2026-12-05.md). Done when: a retreat budget per window and a re-entry counter exist with a pure test. Overlaps the neoincident cards: coordinate, do not duplicate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 retreat attempts per window are bounded, an attack follows within K ticks (fake mover that never moves)
- [x] #2 re-entry depth above 1 fails the test
- [x] #3 test runs for a melee class and a caster
<!-- AC:END -->
