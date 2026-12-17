---
id: TASK-2640
title: 'slbuilds: every SoloLeveling build selectable, inventory and load test'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-06T15:00:00Z'
updated_date: '2026-12-06T15:00:00Z'
labels:
  - bot
  - research
  - unverified-live
  - lane-bot
dependencies: []
priority: medium
ordinal: 737000
card: "slbuilds"
no_milestone: "owner request 2026-12-06: every SoloLeveling build selectable in d.idle"
branch: agent/slbuilds
lane: next
verified: U
owns:
  - "internal/plandata/build-catalog.json"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "internal/leveler/build.go"
  - "internal/leveler/sololeveling_test.go"
  - "cmd/d2bot/autoallocwire.go"
  - "cmd/d2bot/necroplay_test.go"
  - "internal/points/buildcards_test.go"
  - "data/sololeveling-builds.json"
  - "docs/research/sololeveling-build-inventory-2026-12-06.md"
  - "internal/plandata/build-sololeveling_amazon_javazon.json"
  - "internal/plandata/build-sololeveling_amazon_leveling.json"
  - "internal/plandata/build-sololeveling_amazon_start.json"
  - "internal/plandata/build-sololeveling_amazon_witchyzon.json"
  - "internal/plandata/build-sololeveling_assassin_leveling.json"
  - "internal/plandata/build-sololeveling_assassin_start.json"
  - "internal/plandata/build-sololeveling_assassin_trapsin.json"
  - "internal/plandata/build-sololeveling_barbarian_frenzy.json"
  - "internal/plandata/build-sololeveling_barbarian_leveling.json"
  - "internal/plandata/build-sololeveling_barbarian_singer.json"
  - "internal/plandata/build-sololeveling_barbarian_start.json"
  - "internal/plandata/build-sololeveling_barbarian_whirlwind.json"
  - "internal/plandata/build-sololeveling_druid_elemental.json"
  - "internal/plandata/build-sololeveling_druid_fury.json"
  - "internal/plandata/build-sololeveling_druid_leveling.json"
  - "internal/plandata/build-sololeveling_druid_rabies.json"
  - "internal/plandata/build-sololeveling_druid_start.json"
  - "internal/plandata/build-sololeveling_druid_wind.json"
  - "internal/plandata/build-sololeveling_necromancer_bone.json"
  - "internal/plandata/build-sololeveling_necromancer_bonefinal.json"
  - "internal/plandata/build-sololeveling_necromancer_poison.json"
  - "internal/plandata/build-sololeveling_necromancer_start.json"
  - "internal/plandata/build-sololeveling_necromancer_summon.json"
  - "internal/plandata/build-sololeveling_paladin_hammerdin.json"
  - "internal/plandata/build-sololeveling_paladin_smiter.json"
  - "internal/plandata/build-sololeveling_paladin_start.json"
  - "internal/plandata/build-sololeveling_sorceress_blizzballer.json"
  - "internal/plandata/build-sololeveling_sorceress_blova.json"
  - "internal/plandata/build-sololeveling_sorceress_cold.json"
  - "internal/plandata/build-sololeveling_sorceress_leveling.json"
  - "internal/plandata/build-sololeveling_sorceress_meteorb.json"
  - "internal/plandata/build-sololeveling_sorceress_start.json"
evidence: "go test -p 1 ./internal/plandata ./internal/leveler ./internal/points ./internal/combat ./internal/agency ./internal/watch ./internal/gear ./cmd/d2bot ./tools/uishots ok (per package on the worker host, nice 19); tools/preflight-local.sh"
result: "All 34 SoloLeveling build files inventoried (docs/research/sololeveling-build-inventory-2026-12-06.md, data/sololeveling-builds.json): 26 new opt-in tables (Amazon, Assassin, Barbarian, Druid, Necromancer, Paladin Hammerdin and Smiter, Sorceress) next to the 6 existing, Paladin Leveling shares the Hammerdin table, 1 gap (Sorceress Lightning: Lightning and Chain Lightning are blocked). Each class has a SoloLeveling card in the build picker; every table carries the unproven key (picker tier experimental). No default changed, no arena run (offline only), not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner wants every build of the SoloLeveling prior-art bot selectable in d.idle; six Paladin, Sorceress and Necromancer tables existed and the rest were missing. Done when: every build file is a loadable opt-in table or a listed gap with its reason, each is selectable by name and shown in the picker as experimental, and a load test covers the whole catalogue.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Inventory of all 34 SoloLeveling build files with implemented, missing and why (doc and data file)
- [x] #2 26 new opt-in tables, catalogue cards, additive golden regeneration, no default changed
- [x] #3 Load test: every catalogue table parses, its skills resolve, it is selectable by name
- [ ] #4 Live check: pick a new table on a fresh hero in the picker (not run)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
