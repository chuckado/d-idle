---
id: TASK-2100
title: 'slotest: SoloLeveling per-class builds as opt-in tables, arena and leveling comparison'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 735000
card: "slotest"
no_milestone: "owner request 2026-12-05: test the SoloLeveling builds and compare"
branch: agent/slotest
lane: next
verified: U
owns:
  - "internal/plandata/build-sololeveling_paladin_start.json"
  - "internal/plandata/build-sololeveling_sorceress_start.json"
  - "internal/plandata/build-sololeveling_sorceress_leveling.json"
  - "internal/plandata/build-sololeveling_necromancer_start.json"
  - "internal/plandata/build-sololeveling_necromancer_bone.json"
  - "internal/plandata/build-sololeveling_necromancer_summon.json"
  - "internal/plandata/build-catalog.json"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "docs/probes/sololeveling-builds-test-2026-12-05.md"
  - "data/seeds/heldout.json"
result: "Six opt-in SoloLeveling tables (facts re-written as data, licence in the notes, no default changed). Arena clvl 18 Andariel, runner judged, writes after start 0, verified live on the Mac lab: Paladin theirs 8 of 8 vs ours 6 of 8 twice; Sorceress ours 8 and 7 of 8, theirs Start 0 of 8, theirs Fire Ball Leveling 6 of 8; Necromancer 0 of 8 for ours (2 tables) and theirs (floor). Experiment B (leveling speed) NOT run (lab saturated, hours per run). Proposals in docs/probes/sololeveling-builds-test-2026-12-05.md."
evidence: "tools/labmac.sh run bossarena ... -build TABLE -seeds S (10 arms of 8 seeds, runner judged, writes after start 0); go test -p 1 ./internal/plandata ./internal/leveler ./internal/legit ok"
partial: true
partial_reason: "Experiment B (earned leveling speed) not run: lab saturated, hours per run; seeds registered"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner asked to test the SoloLeveling builds and compare them with ours. Done when: their per-class leveling builds exist as opt-in tables (facts re-written as data, provenance and licence in the notes), the arena kill rate at clvl 18 and the leveling speed are measured against ours with intervals, and the probe doc carries the diff table and proposals. No default table changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Six opt-in tables (Paladin, Sorceress, Necromancer) pass TestBuildTablesConsistent and the legit validator
- [x] #2 Experiment A: arena kills of 8 at clvl 18, ours vs theirs, with A/A on ours (seeds registered first)
- [ ] #3 Experiment B: time to clvl 18 earned, ours vs theirs (if the lab row supports it)
- [x] #4 Probe doc with per-class tables, diff table and proposals; no default changed
<!-- AC:END -->
