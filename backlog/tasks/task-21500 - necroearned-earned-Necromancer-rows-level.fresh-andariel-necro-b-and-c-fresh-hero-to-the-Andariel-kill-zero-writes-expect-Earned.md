---
id: TASK-21500
title: 'necroearned: earned Necromancer rows level.fresh-andariel-necro-b and -c (fresh hero to the Andariel kill, zero writes, expect Earned)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T18:20:00Z'
labels:
  - bot
  - feature
  - unverified-live
milestone: m-14
dependencies: []
priority: medium
ordinal: 18207000
card: "necroearned"
branch: agent/earnednecro
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/necroearned.json"
result: "Two earned Necromancer rows in levelfresh.json: level.fresh-andariel-necro-b (sololeveling_necromancer_start, seeds 2860-2865) and -c (necromancer_summoner_normal30, seeds 2866-2871), leveler.gearScore 1, needs read.minions, expect_label Earned (d2scenario validate ok), registered in data/seeds/heldout.d/necroearned.json, tiers T4, setup golden regenerated. No kit_extra or setup (earned). reachcheck: summoner_normal30 no flags; sololeveling_necromancer_start flags only act2_duriel_lair (life 192 vs 220 at clvl 26, met clvl 31; beyond Andariel). Not run live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Two Necromancer earned rows (SoloLeveling start table, shipped summoner table) with read.minions, gearScore 1, expect_label Earned, 6 registered seeds each from 2860
- [x] #2 tiers.json rows, setup golden regenerated, d2scenario validate ok
- [ ] #3 Live: run both rows (not done, no lab run)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
