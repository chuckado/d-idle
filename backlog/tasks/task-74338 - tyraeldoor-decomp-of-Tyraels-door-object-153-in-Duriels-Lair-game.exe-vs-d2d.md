---
id: TASK-74338
title: >-
  tyraeldoor: decomp of Tyrael's door (object 153) in Duriel's Lair, game.exe vs
  d2d
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T20:17:00Z'
updated_date: '2026-12-15T21:20:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 68728000
card: "tyraeldoor"
no_milestone: "docs-only decomposition"
branch: agent/tyraeldoor2
lane: next
verified: U
evidence: "merged via queue #3159 (commit 6c81050, 2026-12-13); not verified live"
owns:
  - "docs/research/decomp-tyrael-door-2026-12-12.md"
exclusive: []
contracts: []
result: "Second pass: game.exe event 1 (0x581490) and the door chain V run in the emulator oracle (tyd_door.py, 12 frame delay); fork branch didle/tyraeldoor-20261212 commit 9137b431a (private forge) opens the door, V run on the lab engine (door NU to OP to ON, footprint cleared, a hero walks through). Proving Ground drill drill.act2.duriel.stepexec still RED for bot reasons (B4 auto-finish, B5 no wait for the door), writes after start 0. No PR candidate. Not verified in a real game."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace doc with Q, deviation, proposed patch, differential idea, wrought needs
<!-- AC:END -->
