---
id: TASK-2091
title: 'arachwalk: disassemble 0x005DED40, replay Arach with the mode logged'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 2091000
no_milestone: "research side card"
card: "arachwalk"
branch: agent/decompwork
lane: next
verified: offline
owns:
  - "docs/research/priorart/arach-walk-check.md"
evidence: "objdump of game.exe 0x5ded40; emulator replay mai3_ais.py Arach 1500 seed 1 with the real body: acts walk 343, modes {2: 343}, path type {13: 343}"
result: "docs/research/priorart/arach-walk-check.md: FUN_005ded40 WALKS (mode 2, path type 13); the upstream oracle hand-labelled it run, so the audit's D2 (723 of 3,000) is an oracle label error and the d2d head needs no charge change. The 101 residual is not a label of the failed back-off (oracle gives idle aidel, same as d2d); its cause needs the fork head, not on the worker host. Emulator only, no game."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the fidelity open items card. Why: proposed by docs/research/priorart/engine-knowledge-2026-12-05.md (card priorartengine). Done when: result says run or walk.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 disassemble 0x005DED40, replay Arach with the mode logged
- [x] #2 result says run or walk
<!-- AC:END -->
