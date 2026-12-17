---
id: TASK-1137
title: 'amazonbow: a fresh Amazon on the default bow table loses her javelin, never wears a bow and levels by bare Attack (clvl 10 after 700 virtual minutes)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-28T11:34:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-17
dependencies:
  - TASK-1109
priority: medium
ordinal: 540000
card: "amazonbow"
lane: next
owns:
  - "internal/plandata/"
  - "internal/bot/"
  - "tools/provingground/scenarios/amazon-assassin.json"
branch: agent/amazonbow
partial: true
partial_reason: "criterion 3 is a lab rerun of amazon.level-1-30 on current main; not run offline"
exclusive: []
contracts: []
result: "Not verified live. #1 cause, U (the lab log dir 20261128-052533 is not on this box, so named from the code and the probe note): the run was on main 88afb1633, which is BEFORE clsfix f6ce98c4b and ownerdec daf6c9f03; under the then default player gear policy equipTodo/ammoPlan refused to buy or wear a first weapon, the Throw row (clvl 1-2) used up the only stack, and the empty hand never got a bow (V by code: those two commits changed exactly that path; they landed after the lab run). #2 the rule is the table's data (ammo key plus main_attack weapon); new internal/plandata/weaponrule_test.go checks the bow table (buys Short Bow then Arrows from start gear) and the javelin table (nothing from a full stack, Javelin when the stack is gone). Build-specific: only the Amazon tables have a weapon-typed main attack (the other fresh classes say any); data lives in build-amazon_*.json. OPEN, outside owns (town/gear): bowTripGold 150 in internal/town/ammo.go is below Short Bow 93-100 plus Arrows 81 (about 174, V smoke-amazon prices), so a trip at 150 gold can wear a bow without a quiver; derive the threshold from gear.StartPurchases costs. #3 needs the lab rerun of amazon.level-1-30 on current main; unticked."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Lab 2026-11-28 on main 88afb1633 (docs/probes/lab-night-results-2026-11-28c.md), amazon.level-1-30 seed 11, fresh hero, zero setup writes: RED after the full 700 virtual minutes, level 10 (wanted 30), skillsspent 10. All 3705 kills read last_skill=Attack; the points went to Fire Arrow 8, Magic Arrow 1, Multiple Shot 1. worn at zone entry reads 4:1/47 5:2/328 (javelin and buckler) for the first 42 entries and only the buckler afterwards; gear risk: medium (no weapon equipped (yours to equip)). The loot lines skip Short Bows for no room (35 lines), the purse stays near zero (invariant economy-stall 285, gold 31 at the end, town-thrash 155, field-entry-no-kit 142) and 346 of the 700 minutes pass in the Blood Moor. The three other fresh classes of the same run killed with a class skill. Done when the three criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The cause of the empty weapon slot is named from the lab log (run dir 20261128-052533 of the labops3 lab checkout: worn reads 4:1/47 for 42 zone entries, then never a weapon again), tagged V or U
- [x] #2 A fresh Amazon on amazon_bow_normal30 gets and wears a bow with arrows (bought or picked up) before the first bow skill point is spent, or the default table for a fresh Amazon is the javelin one; the rule is data of the build, tested for the Amazon and one other class whose first skill needs a weapon type
- [ ] #3 amazon.level-1-30 on the lab: kills by a class skill, not only Attack, and the level line of the scenario is met or the remaining gap is named
<!-- AC:END -->
