---
id: TASK-6110
title: 'casterrestock: gate kit short in the field holds for gold, then walks home to restock; caster mana floor follows the belt plan'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T10:30:00Z'
updated_date: '2026-12-07T10:30:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 735140
card: "casterrestock"
no_milestone: "found by card sorcearned (TASK-5410, blocker 7) on a fresh earned Sorceress run"
branch: agent/casterrestock
lane: next
verified: U
ship: on
owns:
  - "internal/task/gate.go"
  - "internal/task/executor.go"
  - "internal/task/casterrestock_test.go"
evidence: "lab run level.fresh-andariel-sorc-a Sorceress seed 2712 (worker host, bot b83a6e48e, docs/probes/sorc-earned-2026-12-07.md blocker 7): 04:17 EST in Black Marsh, clvl 11, 50 gold, the Andariel gate said '2 mana potions < 3 (caster)', the gate's chores step skipped itself (purse below manaPotGold) and the chunk parked 'gave up after 3 tries'; from 04:20 on, with 729 gold, the bot's own town loop restocked and left by waypoint, the still-queued quest chores step in the field could not splice the walk home (executor splice depth stuck at its cap) and the chunk parked 'chores run in town' 7 times. Andariel's supply profile asks 2 mana potions of an 8-box belt, the gate a flat 3."
result: "Three class-generic fixes in internal/task, no knob, no data change. (1) Executor: the splice depth bounds one tick (reset each tick) and a prerequisite already queued is not spliced again, so a queued chores step in the field always splices the walk home (StepGoHome, town.ToTown: portal, else waypoint or walk). (2) Boss gate: a kit shortfall the chores trip cannot fix because the purse cannot pay (gold below manaPotGold or the supply plan's Short) is a needs_gold_farm hold under the board, never counted toward a park. (3) The boss gate's caster mana floor is the gate's ManaPots lowered to the supply plan's clamped mana minimum (profile beltSlots, belt mana boxes plus pack buffer; absent for builds whose data uses no mana potions) and fitMana, as the road guards do. Build-specific part: none in code; the mana floor comes from supply/profiles.json and the build's mana need. Checked, unchanged: out-of-mana melee fallback exists (resource.AttackChoice; seed 2712 log: 41 melee fallbacks, 412 back-offs), the tome is topped to town.tpTomeTarget (7). Tests: TestGateKitShortInTheFieldHoldsForGoldThenRestocks (Sorceress mana, Paladin healing), TestQueuedChoresStillSplicesTheWalkHome (fails on the old executor), TestGateManaFloorFollowsThePlan. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a caster short of the Andariel gate's mana potions in the field parked the quest over and over (8 tapper stops spent): broke, the chores step skipped itself; with gold, the queued chores step could not splice the trip home; and the gate asked 3 mana potions where the belt plan asks 2. Done when: the hero holds for gold instead of parking, walks or portals home to restock once it can pay, and the gate's mana floor matches the belt plan, tested on two builds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A queued chores step in the field always splices the walk home (executor splice depth per tick, deduplicated)
- [x] #2 A gate kit shortfall the purse cannot pay is a needs_gold_farm hold, not a counted failure
- [x] #3 The boss gate's caster mana floor is clamped to the supply plan's mana minimum
- [x] #4 Tests on a Sorceress and a Paladin, the splice test failing on the old code
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
