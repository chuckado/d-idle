---
id: TASK-69121
title: 'decompnext: healer talk refills stamina in game.exe, not in d2d (prnext6 differential)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T00:31:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
dependencies: []
priority: medium
ordinal: 68704000
card: "decompnext"
no_milestone: "downtime decomp pull"
branch: agent/decompnext
lane: next
verified: U
controls: "free: docs and emulator run of game.exe code plus a fork unit test, no game run"
result: "game.exe FUN_00578d30 refills life, mana and stamina; d2d rules::heal not stamina. V run emulator differential: 11,968 of 20,006 cases differ before (seed 7: 11,896), 0 after the one-line fix; local fork branch didle/healer-stamina-pr f339e219c, not posted, needs rebase, full ctest and Opus verifier. Offline, not verified live."
owns:
  - "docs/probes/healer-stamina-2026-12-11.md"
  - "tools/emu/pn6_heal.py"
  - "tools/emu/pn6_inc.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Differential run: game.exe FUN_00578d30 vs d2d rules::heal, before and after
- [x] #2 Trace doc written with V/U tags
<!-- AC:END -->
