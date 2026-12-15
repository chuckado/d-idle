---
id: TASK-1850
title: 'monfid2c: static fidelity audit of the late Act 2 monster classes (Normal) against game.exe'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T12:00:00Z'
labels:
  - d2d
  - research
dependencies: []
priority: medium
ordinal: 738000
card: "monfid2c"
no_milestone: "follows the fidelity line (monfid1, monfid2)"
branch: agent/monfid2c
lane: next
verified: offline
evidence: "docs/research/act2-monster-fidelity-c-late-2026-12-05.md"
controls: "static audit only: no emulator job, no game; V run counts are those of the cited earlier traces; V read of game.exe by disassembly and of the fork head"
result: "docs/research/act2-monster-fidelity-c-late-2026-12-05.md: 16 late Act 2 Normal ids from data in 14 families plus bosses and uniques; 9 MATCH, 1 DEVIATES (Specter and Apparition mana drain row dropped by d2d, V read on both sides, no run), 5 UNTESTED; ranked top 10, chart data, drill recipe, no PR candidate. Static only: no emulator, no game; V run counts are the earlier traces. NOT verified: any re-run at the fork head."
owns:
  - "docs/research/act2-monster-fidelity-c-late-2026-12-05.md"
  - "docs/research/data/act2-c-fidelity-chart.json"
  - "tools/emu/mf2c_classes.py"
  - "tools/emu/mf2c_mix.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: part C of the Act 2 fidelity audit (owner request 2026-12-05): the later Act 2 levels (Canyon of the Magi, Ancient Tunnels, Arcane Sanctuary, the seven Tal Rasha tombs, Duriel's Lair). Done when: class list from data, per-family verdict rows, layers, ranked deviations, chart data, no emulator job.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Class list of every monster id that spawns in the Part C levels in Normal, derived from levels.txt and monstats
- [x] #2 One verdict row per family with tags and the layer status against the fork head
- [x] #3 Ranked deviations and untested items with closing steps, bot findings, chart data
<!-- AC:END -->
