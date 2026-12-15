---
id: TASK-41400
title: 'decomp74: run the Act 3 orb, Council death slot and Durance stairs from game.exe, game.exe vs d2d vs bot'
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
ordinal: 4140000
card: "decomp74"
no_milestone: "turns the read-only Act 3 items of decomp68 into V run before the earned Act 3 work; a one-off decomposition"
branch: agent/decomp74
lane: next
verified: U
owns:
  - "docs/research/decomp74-act3-orb-2026-12-10.md"
  - "tools/emu/d74_orb.py"
  - "tools/emu/d74_run.sh"
exclusive: []
contracts: []
evidence: "tools/emu/d74_run.sh: the object dispatcher FUN_00584420 -> FUN_005bb980 (120 cases), the Council death slot FUN_005bbc00 through FUN_00543a30 (96 cases), FUN_005bbb70 / FUN_00582180 and the mist hit FUN_005abee0 + FUN_00581490, run from their real entries under the emulator with the real 1.14d tables: 0 mismatches against the rule read from the disassembly"
result: "decomp68 orb and Council items confirmed by running game.exe: the orb counts a click only in mode 0 with qf2 as the current weapon and an empty cursor, breaks on the second, needs no Council kill; the flail drops at the first death of a bound unit per needy player, the Cube at the second, the orb monster is skipped, and with nobody needing a flail the round never closes; stairs 386 take no click before mode 2, which follows the mist's hit by 9 frames (flight about 210 frames, I). Bot: the orb loop is correct (2 clicks), the class-347 script is dead (about 95 s per run), nothing clicks stairs 386. d2d deviations D1 D2 (game side only); no PR candidate. Verified under the emulator on the worker host; no live game."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Run FUN_005bb980 (orb), FUN_005bbc00 (Council death) and the Durance stairs functions from their real entries in the emulator; compare with d2d and the bot; give the fix list.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Orb operate cases (weapon, cursor, counts, Council state) run from the dispatcher entry
- [x] #2 Council death order and the flail and Cube rounds run from the death dispatcher
- [x] #3 Stairs modes and the mist hit run; the flight time stated with its tag
- [x] #4 d2d compared, bot click loop read, fix list with file:line, drill recipe
<!-- AC:END -->
