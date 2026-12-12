---
id: TASK-52200
title: 'decomp74 recheck: which units get quest record 0x13 from game.exe''s own attach path (Council, orb monster)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T23:30:00Z'
updated_date: '2026-12-10T23:30:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 5220000
card: "councilre"
no_milestone: "settles whether the held w-act3 branch rests on a hand bind; a one-off recheck"
branch: agent/councilre
lane: next
verified: U
owns:
  - "docs/research/decomp74-recheck-2026-12-10.md"
  - "tools/emu/cr_*"
  - "docs/research/data/councilre/*"
exclusive: []
contracts: []
evidence: "tools/emu/cr_attach.py: the real room population of Travincal (3 difficulties x 3 seeds) and Durance 3 (2 seeds) with observation hooks on FUN_005436b0; data in docs/research/data/councilre/"
result: "see the trace: record 0x13 is attached by game.exe to exactly four units in Travincal in 9 of 9 runs (the three Council leaders, superuniques 26, 27, 29 = two class 345 and one class 346, through FUN_005a4440 / FUN_005a4b60 switch tables, and the orb monster class 366 through FUN_005b1cf0); their company and class 347 never get it; so the flail drops at the first death of a LEADER, not of any Council-class unit. Class 347 has no attach path anywhere (it only appears in Durance 3, unbound). w-act3's roster change stays right, its comments need one sharpening. Docs and emulator only."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Re-derive which monsters carry quest record 0x13 from the game's own attach path (no hand bind), and what that means for decomp74 Q5/Q6, the dead class-347 script and the held w-act3 branch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Attach functions and classes found in the disassembly and run from the real room population
- [x] #2 Verdict per claim of decomp74 (CONFIRMED / CHANGED / STILL U)
- [x] #3 Verdict per change of the held w-act3 branch with file:line
<!-- AC:END -->
