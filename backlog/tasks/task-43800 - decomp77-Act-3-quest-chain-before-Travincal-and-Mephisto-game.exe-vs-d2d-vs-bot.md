---
id: TASK-43800
title: 'decomp77: the Act 3 quest chain before Travincal and Mephisto (Khalim relics, Cube, Lam Esen, Gidbinn, Golden Bird) under the emulator'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T22:00:00Z'
updated_date: '2026-12-10T22:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4380000
card: "decomp77"
no_milestone: "settles which Act 3 quests the bot must run and where its Act 3 board is wrong; a one-off decomposition"
branch: agent/decomp77
lane: next
verified: U
owns:
  - "docs/research/decomp77-act3-chain-2026-12-10.md"
  - "tools/emu/d77_*"
  - "docs/research/data/decomp77-*"
exclusive: []
contracts: []
evidence: "tools/emu/d77_chest.py (the three relic chests from the real object dispatcher, 27 cases + a 40-seed gold sweep, 0 mismatches), d77_units.py and d77_reach.py (levels 76 78 85 88 89 91 92 93 94, 8 seeds), d77_diff.sh (d2d vs game.exe, 6 seeds)"
result: "see the trace: the three relic chests, their levels and the lever are fixed by V run (405 heart in 93, 407 eye in 85, 406 brain in 91, one each, reachable on foot in 8 of 8 seeds); chest drops equal game.exe's rule; the Gidbinn hand-in NPC is Ormus (class 255, V read) and the real drop is g33 after a guardian pack, both different from the bot; Lam Esen and the optional quests are not in the default campaign. Docs and emulator only; no live game, no Go change, no PR candidate."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Decompose the Act 3 chain the bot must finish before Travincal and Mephisto: Khalim's Eye, Brain, Heart and Flail, the Cube, Lam Esen, the Blade of the Old Religion, the Golden Bird; compare game.exe, d2d and the bot's Act 3 board.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Relic chests: operate functions run from the real dispatcher, levels and reach by V run
- [x] #2 Mandatory vs reward quests classified; the Cube and Will use stated
- [x] #3 Bot Act 3 board gaps listed with file:line
<!-- AC:END -->
