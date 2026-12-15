---
id: TASK-2687
title: 'act3fid: Act 3 Normal monster fidelity, game.exe 1.14d vs d2d (34 families, think replay, mode rate, population)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-06T10:00:00Z'
updated_date: '2026-12-06T13:00:00Z'
component: docs
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 735000
card: "act3fid"
no_milestone: "follows the Act 1 and Act 2 fidelity audits"
branch: agent/act3fid
lane: next
verified: U
owns:
  - "docs/research/act3-monster-fidelity-2026-12-06.md"
  - "docs/research/data/act3-fidelity-chart.json"
  - "docs/research/data/act3-population.tsv"
  - "docs/research/fidelity-matrix.md"
  - "tools/emu/mf3_*"
  - "tools/research/act3_chart_gen.py"
  - "tools/research/check_act3_chart.py"
  - "backlog/tasks/task-2687 - act3fid-Act-3-Normal-monster-fidelity-game.exe-1.14d-vs-d2d.md"
evidence: "37 AIs x 3,000 fresh game.exe cases replayed at the fork head (33 equal, Arach 832, Fetish 13, Will-o-Wisp 52 at an unreachable input, Wraith label); mode rate 100,000 Act 3 cases 0 differ; game.exe's own Act 3 population 31,466 units, 29,429 plain, 0 stat differences"
result: "docs/research/act3-monster-fidelity-2026-12-06.md: 34 families, 8 MATCH, 6 DEVIATES, 20 UNTESTED; new read deviations FetishAura and the Mosquito skill missing in d2d; chart data act3-fidelity-chart.json; matrix rows updated. Emulator runs only (no game, no live check). No PR candidate."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Acts 1 and 2 were audited; Act 3 Normal (Kurast to Mephisto) was not. Done when: every Act 3 Normal family has a verdict per layer with tags, the deviations are listed with a differential plan, and the matrix rows are updated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace doc with class list, per-family verdicts, layers, deviations D1.., bot findings B1.., ranking, drill recipe
- [x] #2 Chart data in the Act 1 schema, checked; combined builder and checker rerun
- [x] #3 Matrix rows updated (proposed text in the doc)
<!-- AC:END -->
