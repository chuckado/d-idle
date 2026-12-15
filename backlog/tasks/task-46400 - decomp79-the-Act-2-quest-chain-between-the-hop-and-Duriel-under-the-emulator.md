---
id: TASK-46400
title: 'decomp79: the Act 2 quest chain between the hop and Duriel (chests, tombs, Canyon, Staff) under the emulator'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T23:00:00Z'
updated_date: '2026-12-10T23:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4640000
card: "decomp79"
no_milestone: "settles what the earned Act 2 run must pass and where the bot's Act 2 chain is wrong; a one-off decomposition"
branch: agent/decomp79
lane: next
verified: U
owns:
  - "docs/research/decomp79-act2-chain-2026-12-10.md"
  - "tools/emu/d79_*"
  - "docs/research/data/decomp79-*"
exclusive: []
contracts: []
evidence: "tools/emu/d79_chest.py (the three Staff part chests from the real object dispatcher, 27 cases + a 40-seed gold sweep, 0 mismatches), d79_units.py, d79_reach.py, d79_tombs.py (levels 40..73, 8 seeds; the tomb roll over 40 seeds), d79_diff.sh (d2d vs game.exe: 78 of 78 plus level 46 40 of 40)"
result: "see the trace: chests 354/355/356 and altar 149 are fixed by data and reachable on foot 8 of 8; the orifice is in act +0x94 (40 of 40, d2d's roll equal); chests are once-only (27 cases, 0 mismatches); d2d equals game.exe on all levels compared. Bot: the Canyon is never opened without the waypoint cheat (no step takes the journal portal), the tomb scan restarts at 66 and pays up to 4 minutes per wrong tomb (half the seeds), openAndTake clicks before it looks. Docs and emulator only; no live game, no Go change, no PR candidate."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Decompose the Act 2 chain between the Act 1 to 2 hop and Duriel: Radament's chests, the Cube, the Staff parts, the true tomb, the Canyon, the orifice; compare game.exe, d2d and the bot's Act 2 task layer and board.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Chests, altar and tomb levels, objects and reach by V run over 8 seeds; the tomb roll over 40
- [x] #2 Part chests run from the real dispatcher; d2d level data compared
- [x] #3 Bot Act 2 risks ranked with file:line; what tonight's runs cannot reach
<!-- AC:END -->
