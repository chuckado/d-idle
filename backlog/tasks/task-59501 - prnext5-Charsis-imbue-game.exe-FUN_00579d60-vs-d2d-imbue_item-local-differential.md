---
id: TASK-59501
title: >-
  prnext5: Charsi's imbue, game.exe FUN_00579d60 vs d2d imbue_item (local
  differential)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T14:33:00Z'
updated_date: '2026-12-15T20:58:00Z'
labels:
  - d2d
  - research
  - lane-lab
milestone: m-18
dependencies: []
priority: medium
ordinal: 58401000
card: "prnext5"
branch: agent/prnext5
lane: next
verified: U
evidence: "merged via queue #2919 (commit f1b596d, 2026-12-11); not verified live"
result: "Charsi imbue: game.exe sets creation-record bit 0x20 in FUN_00579d60 and FUN_005c1260 then adds the item level as percent add to the class skill count and level rolls; d2d used add 0. Differential (game.exe FUN_00579d60 from its entry under the emulator vs compiled d2d imbue_item): 816 of 1050 class-base imbues differ before, 0 after; 960 mixed-base imbues, 11,862 eligibility cases and upstream igo/drop oracles equal. Local fork branch didle/imbue-diff (tip 35c6cbe61) on the private remote only; independent verifier not run; not verified live."
owns:
  - "docs/research/prnext5-imbue-2026-12-11.md"
  - "docs/upstream/drafts/imbue-*"
  - "tools/emu/pn5_*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the bot imbues a weapon or body armor in Act 1 and d2d's imbue was written from a read only. Done when: game.exe's imbue handler is run from its entry against d2d and the verdict (a deviation with a before/after count, or none) is written in docs/research/prnext5-imbue-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 differential run, verdict recorded
<!-- AC:END -->
