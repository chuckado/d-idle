---
id: TASK-43700
title: 'decomp76: Baal kill writes, next difficulty unlock and hop, G7 synthetic save faithfulness'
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
ordinal: 4370000
card: "decomp76"
no_milestone: "settles the last open Act 5 pieces (Baal credit, difficulty unlock, hop) before the bot fixes; a one-off decomposition"
branch: agent/decomp76
lane: next
verified: U
owns:
  - "docs/research/decomp76-baal-unlock-2026-12-10.md"
  - "tools/emu/d76_*"
  - "docs/research/data/decomp76-*"
exclusive: []
contracts: []
evidence: "tools/emu/d76_baal.py (kill 264 cases, party 63, join 81) and d76_diffbox.py (64): game.exe FUN_00543a30 -> FUN_0058df20 and its callbacks, FUN_00538680, the char-select difficulty box FUN_00439780, 0 mismatches"
result: "Baal's kill (V run): word 0x28 bits 13 and 0 and progression max(old, 5 x (d+1)) only for players in level 132, others bit 14, saved in the same call; the next difficulty is the progression byte alone (char select asks from 5, Hell from 10). G7 synthetic save: PARTIAL (bit 0 detection faithful; word 0x8001 vs 0x2001 and progression 0 vs 5(d+1) differ). Bot: the hop cannot work (okDifficulty refuses, Return opens the difficulty box and no key is sent). No PR candidate. Verified under the emulator on the worker host; no live game."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Decompose Baal's death in game.exe (which quest word and byte it writes, who gets credit), the next-difficulty unlock at character select, compare the G7 synthetic save with it, and list the bot fixes for the hop.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 The kill's writes run from the real entry and compared with a rule
- [x] #2 The G7 synthetic save compared byte by byte, verdict given
- [x] #3 Bot fixes listed with file:line; no PR candidate unless proven
<!-- AC:END -->
