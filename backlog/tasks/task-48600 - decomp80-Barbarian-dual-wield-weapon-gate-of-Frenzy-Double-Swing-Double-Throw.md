---
id: TASK-48600
title: 'decomp80: Barbarian dual wield, the weapon gate of Frenzy, Double Swing, Double Throw'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T19:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4860000
card: "decomp80"
no_milestone: "answers the open B5 of skbarb-trace and the Barbarian audit"
branch: agent/decomp80
lane: next
verified: U
owns:
  - "docs/research/decomp80-barb-dual-wield-2026-12-10.md"
  - "tools/emu/d80_gate.py"
  - "tools/emu/d80_port.py"
evidence: "tools/emu/d80_gate.py run (FUN_00647960 from its real entry, 7,056 cases), pairs (FUN_0063dbc0, 5,103 cases) and flag under upstream's emulator; d80_port.py: d2d hands_ok port vs game.exe 0 of 5,103 differ"
result: "Frenzy and Double Swing need a melee-type item in BOTH hands (Skills.txt itypea1 = itypeb1 = mele; FUN_00647960 status 2 otherwise, V run); one weapon or a shield makes the client swing plain Attack (AttackNoMana); Double Throw needs two thrown weapons. A Barbarian's two-hand sword counts as one-handed. Owner kit from clvl 24: two one-handed melee weapons, no shield; the arena kit (shield in the left hand at T10, T18, T24, T30) never casts Frenzy. No d2d deviation, no PR candidate. Offline emulator only, no live game."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Decompose the weapon requirement of the Barbarian's dual-wield skills in game.exe 1.14d against d2d and the bot.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Skill-usable function run from its real entry for one weapon, weapon plus shield, two weapons, two-hander, bare hands
- [x] #2 d2d and bot compared, kit requirement stated
<!-- AC:END -->
