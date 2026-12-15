---
id: TASK-2870
title: 'act5fid: Act 5 Normal monster fidelity, game.exe 1.14d vs d2d (21 families, think replay, oracles, population)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-06T10:30:00Z'
updated_date: '2026-12-06T17:30:00Z'
component: docs
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 735500
card: "act5fid"
no_milestone: "follows the Act 1 to Act 3 fidelity audits"
branch: agent/act5fid
lane: next
verified: U
owns:
  - "docs/research/act5-monster-fidelity-2026-12-06.md"
  - "docs/research/data/act5-fidelity-chart.json"
  - "docs/research/data/act5-population.tsv"
  - "docs/research/fidelity-matrix.md"
  - "tools/emu/mf5_*"
  - "tools/research/act5_chart_gen.py"
  - "tools/research/check_act5_chart.py"
  - "backlog/tasks/task-2870 - act5fid-Act-5-Normal-monster-fidelity-game.exe-1.14d-vs-d2d.md"
evidence: "34 AIs x 3,000 fresh game.exe cases replayed at the fork head 4a766efab (29 equal; Ancient 468 generator artifact, Putrid Defiler 8, Generic Spawner 7, Catapult Spotter 4, Imp Ride 1); mode rate 100,000 Act 5 cases, boss_level 136,624 (45,348 Act 5), hit length 110,836, missile record 29,471, Baal oracles 10,541 (after one input), game.exe population 50,572 units: all 0 differ"
result: "docs/research/act5-monster-fidelity-2026-12-06.md: 21 families, 5 MATCH, 0 DEVIATES, 16 UNTESTED; chart data act5-fidelity-chart.json (standalone, checked), population table, matrix rows MAF01 to MAF08; four upstream Baal oracles found stale (room_spot input), no new d2d deviation proven, no PR candidate. Emulator runs only (no game, no live check). Act 2 already has chart data and matrix rows."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Acts 1 to 3 were audited; Act 5 Normal (Harrogath to Baal) was not. Done when: every Act 5 Normal family has a verdict per layer with tags, the deviations are listed with a differential plan, the matrix rows and the chart data exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace doc with class list, per-family verdicts, layers, deviations, bot findings, ranking, drill recipe
- [x] #2 Chart data in the Act 1 schema, checked; combined builder and checker rerun
- [x] #3 Matrix rows added (MAF01 to MAF08)
<!-- AC:END -->
