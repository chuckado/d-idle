---
id: TASK-1840
title: 'monfid2b: Act 2 dungeon monster fidelity, game.exe vs d2d (Sewers to Maggot Lair)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T16:00:00Z'
updated_date: '2026-12-05T17:00:00Z'
labels:
  - d2d
  - research
  - lane-lab
dependencies: []
priority: medium
ordinal: 735000
card: "monfid2b"
no_milestone: "part B of the Act 2 fidelity audit (monfid2 line)"
branch: agent/monfid2b
lane: next
verified: U
owns:
  - "docs/research/act2-monster-fidelity-b-dungeons-2026-12-05.md"
  - "docs/research/data/act2-b-fidelity-chart.json"
  - "tools/emu/mf2b_classes.py"
  - "tools/emu/mf2b_killmix.py"
  - "tools/emu/mf2b_weights.py"
  - "tools/emu/mf2b_thinkdiff.py"
  - "tools/emu/mf2b_chart.py"
  - "tools/emu/mf2b_gen.py"
evidence: "docs only: class list from the patched MPQ tables (D), think text of 21 AIs compared with the head by script (18 identical, 3 renames, V read); no emulator job (daytime); night commands written, not run"
result: "Trace of 31 Act 2 dungeon ids in 16 family rows (6 MATCH, 1 DEVIATES, 9 UNTESTED), chart data json, one deviation found by reading (Black Locust stamina drain not applied in d2d, game side inferred), ranked top 10 with closing steps, night-run commands. NOT run: any emulator differential (outside the 23:00 to 07:00 EST window), the fork head replay, any live check. No PR candidate."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked whether d2d behaves like game.exe for every Act 2 monster family. Done when: the dungeon levels of the first half of Act 2 have a family table, layers, ranked deviations and closing steps (docs/research/act2-monster-fidelity-b-dungeons-2026-12-05.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with class list from data, family rows, layers, deviations, ranking, bot findings, matrix texts
- [x] #2 chart data json (families x layers)
- [ ] #3 night run on the fork head (think replay, D1 differential): commands in section 13, to run 23:00 to 07:00 EST
<!-- AC:END -->
