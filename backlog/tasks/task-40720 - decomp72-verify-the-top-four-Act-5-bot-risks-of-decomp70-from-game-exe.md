---
id: TASK-40720
title: 'decomp72: verify the top four Act 5 bot risks of decomp70 from game.exe, game.exe vs d2d vs bot'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T21:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4072000
card: "decomp72"
no_milestone: "verifies the decomp70 bot risks B1 to B4 before the earned Act 5 work; a one-off decomposition"
branch: agent/decomp72
lane: next
verified: U
owns:
  - "docs/research/decomp72-act5-verify-2026-12-10.md"
  - "tools/emu/d72_gates.py"
  - "tools/emu/d72_throne.py"
  - "tools/emu/d72_run.sh"
exclusive: []
contracts: []
evidence: "tools/emu/d72_run.sh: game.exe FUN_005b5880 (object 566, 480 cases), FUN_0058d400 (stairs 547, 144 cases), the Ancients credit through FUN_00543a30 -> FUN_0058c9a0 (146 lines) and the throne think FUN_005ef320 with game.exe's own near-unit search (60 cases) run from their real entries under the emulator: 0 mismatches against the rule read from the disassembly"
result: "decomp70 B1 to B4 confirmed (V run): Tyrael's portal is a click on object 566 (expansion, word 0x1a bit 0 or 13, Act 4 level), the Summit stairs 547 are an object with two clicks gated by word 0x27 bit 0 or 1 plus the Rite won in this game, the throne Baal becomes class 559 after wave 5 (Corpse Explode lull, no monster near) and the Chamber portal is silent until he walks in, and a wave waits while any alignment-0 living monster is within octagonal distance 63 of Baal (no timeout). d2d agrees on the logic; two cosmetic deviations, no PR candidate. Bot minimal fixes in the doc (act4.go:154, act5.json:25, boss/act5.go, waves.go:160). Verified under the emulator on the worker host; no live game."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Verify the top four bot risks of the decomp70 Act 5 trace by reading game.exe's real functions and running them from their entries under the emulator; compare with d2d and the bot; give the minimal fixes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 B1 to B4 each confirmed, refuted or partly, with addresses and tags
- [x] #2 game.exe's gates run from their real entries (portal 566, stairs 547, Ancients credit, throne think)
- [x] #3 d2d compared; deviations listed; no PR candidate
- [x] #4 The bot's code and the minimal fix per finding, drill recipe
<!-- AC:END -->
