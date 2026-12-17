---
id: TASK-69130
title: >-
  decompnext3: El2 and El3 take El1's numbers in game.exe, not in d2d (monster
  El rows)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T02:24:00Z'
updated_date: '2026-12-15T21:12:00Z'
labels:
  - d2d
  - research
  - lane-lab
milestone: m-18
dependencies: []
priority: medium
ordinal: 68714000
card: "decompnext3"
branch: agent/decompnext3
lane: next
verified: U
evidence: "merged via queue #3044 (commit ea313ed, 2026-12-12); not verified live"
controls: "free: docs and emulator run of game.exe code plus a fork unit test, no game run"
result: "game.exe FUN_005a4f50 gives El2 and El3 El1's min, max and length (mask 0x40 + slot, V read) and skips a chance of 0; d2d reads each slot's own columns and 0 as 100. V run emulator differential: 64 of 867 game rows fail before, 0 after the 7-line fix; El drain record amounts equal on 2,940 of 2,940 cases (MA18 closed on the d2d side). Local fork branch didle/el-slot-numbers tip 6476a3c0f on the private remote, not posted; needs rebase, full ctest and Opus verifier. Offline, not verified live."
owns:
  - "docs/probes/el-slot-numbers-2026-12-11.md"
  - "docs/upstream/drafts/el-slot-numbers.md"
  - "tools/emu/dn3_drain.py"
  - "tools/emu/dn3_chain.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the next open item of the El side part (matrix MA18 to MA20): verify the El drain rows and the El slots of every MonStats class against game.exe, after decomp56 compared the stat words. Done when: the differential ran before and after on every row and the trace says what is proven.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Differential run: game.exe FUN_005a4f50 vs d2d monster_stats on every El row, before and after
- [x] #2 Trace doc written with V/U tags
<!-- AC:END -->
