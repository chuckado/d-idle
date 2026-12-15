---
id: TASK-45500
title: 'decomp78: the Gidbinn (Blade of the Old Religion) guardian pack, drop rule and hand-in, game.exe vs d2d vs bot'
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
ordinal: 4550000
card: "decomp78"
no_milestone: "settles the missing guardian-pack kill step of the bot's Blade leg; a one-off decomposition"
branch: agent/decomp78
lane: next
verified: U
owns:
  - "docs/research/decomp78-gidbinn-2026-12-10.md"
  - "tools/emu/d78_*"
  - "docs/research/data/decomp78-*"
exclusive: []
contracts: []
evidence: "tools/emu/d78_gid.py: kill (40 cases from the real death dispatcher), timer (32 cases from the real timer callback), minions (400 seeds), bossflag (all 734 classes); data in docs/research/data/decomp78-*.txt"
result: "see the trace: the pack leader is class 407 (fetish11) with 3 to 6 minions of class 143 (fetish3); the Gidbinn g33 drops from the FIRST death of any unique, champion, flag-8 or boss-class unit after the pack exists (not tied to the leader: V run, 40 cases); the timer makes the pack only with a player in the altar's room (one look). The Gidbinn is optional (Ormus takes it, bit 5 to 6). d2d differs in the drop trigger (leader id only) and the minion count (2 to 7 vs 3 to 6); both by reading on the d2d side, no differential run, no PR candidate. Docs and emulator only."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Decompose the Gidbinn guardian pack: unit class, spawn condition, drop rule, quest bits, hand-in NPC; compare d2d and the bot's Blade leg; give the missing kill step as data.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Pack class, minions, spawn condition and drop rule by V run from the real entries
- [x] #2 d2d deviations listed with the differential that would prove them
- [x] #3 Kill-step spec for the bot as data, and the mandatory-or-optional answer
<!-- AC:END -->
