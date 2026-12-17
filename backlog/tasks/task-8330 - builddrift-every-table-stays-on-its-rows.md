---
id: TASK-8330
title: 'builddrift: every hero stays on its build table (held points, free start skill, build-drift invariant)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T17:05:00Z'
updated_date: '2026-12-07T17:05:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 734100
card: "builddrift"
no_milestone: "owner direction 2026-12-07, follows sorcaheadhold (TASK-8140)"
branch: agent/builddrift
lane: next
ship: on
verified: U
owns:
  - "internal/leveler/plan.go"
  - "internal/leveler/autoalloc.go"
  - "internal/leveler/leveler.go"
  - "internal/leveler/build.go"
  - "internal/leveler/drift.go"
  - "internal/leveler/builddrift_test.go"
  - "internal/leveler/early_test.go"
  - "internal/leveler/unlocks.go"
  - "internal/leveler/unlocks_test.go"
  - "internal/plandata/build-fallback-lightning.json"
  - "internal/plandata/build-fallback-lightning-v2.json"
  - "internal/plandata/build-fallback-lightning-v3.json"
  - "internal/plandata/build-necromancer_summoner_endgame90.json"
  - "internal/plandata/build-necromancer_summoner_guide.json"
  - "internal/plandata/build-necromancer_summoner_sme.json"
  - "internal/plandata/build-primary-blizzard.json"
  - "internal/plandata/build-sololeveling_necromancer_summon.json"
  - "internal/buildfile/testdata/necromancer-summoner-guide.json"
  - "internal/buildfile/testdata/necromancer-summoner-sme.json"
  - "docs/plan/data/build-necromancer_summoner_guide.json"
  - "docs/plan/data/build-necromancer_summoner_sme.json"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "internal/bot/invariants.go"
  - "internal/bot/invariants_test.go"
  - "docs/leveler.md"
  - "docs/invariants.md"
evidence: "go test -run TestEveryTableStaysOnItsRows ./internal/leveler (all 66 tables, clvl 2-30, production HaveFor/DBRule/Plan path with start skill and item +skills); go vet + go test -p 1 of internal/leveler, internal/plandata, internal/bot on the worker host at nice 19; Paladin earned logs arm A and B checked offline"
result: "Property test over every build table (all classes, SoloLeveling and defaults): before the fix every Sorceress and Necromancer table ran one point ahead (the charstats start skill counted as a table point and as a quest point) and the Fire Ball Sorceress switched to the legacy table at clvl 22-23 (SelectBuild looked at new-table rows to clvl 15 only); primary-blizzard bought Blizzard prerequisites off the table; seven tables put a 20th point into the start skill (refused by the game). Paladin, Amazon, Assassin, Barbarian, Druid tables passed. Fixed: Have.Free (start skill free, QuestPoints too), the planner HOLDS a point whenever the next row is refused (never a later row), SelectBuild checks the whole fresh table, data rows fixed (necromancer summoner guide/sme through their goal files, Raise Skeleton to 19 hard points, tables regenerated; tablerotations golden regenerated for primary-blizzard), runtime hard invariant build-drift (first divergence named, held points not drift). Class-agnostic: start skill from charstats data. Live Paladin earned logs: arm A (paladin-normal30-v2, 17 logs) no drift; arm B (sololeveling_paladin_start) no skill drift. NOT verified live (no run)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner direction 2026-12-07: in game only a skill's level requirement and prerequisites decide when a point can go in, item +skills never; a hero must stay on its build table exactly, a point the next row cannot take yet is held. The earned Sorceress of seed 2710 drifted (TASK-8140). Done when: a property test levels every table of every class through the production path and holds the prefix rule, the failures are fixed as data or class-agnostic planner code, and a runtime invariant flags any earned run that drifts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Property test TestEveryTableStaysOnItsRows over every table (clvl 2-30, start skill, item +skills, quest points) with the failures reported per table and class
- [x] #2 Failures fixed: start skill free (Have.Free, QuestPoints), strict hold, SelectBuild whole-table check, table data (prerequisite order, start-skill max level)
- [x] #3 Runtime hard invariant build-drift names the first divergence and never fires on a held point
- [x] #4 Paladin earned logs (arm A and arm B) checked for drift
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
