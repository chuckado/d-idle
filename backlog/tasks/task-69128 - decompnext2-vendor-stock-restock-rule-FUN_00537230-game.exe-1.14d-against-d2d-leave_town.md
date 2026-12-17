---
id: TASK-69128
title: >-
  decompnext2: vendor stock restock rule FUN_00537230 (game.exe 1.14d) against
  d2d leave_town
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T01:51:00Z'
updated_date: '2026-12-15T21:12:00Z'
labels:
  - docs
  - oracle
  - lane-lab
dependencies: []
priority: medium
ordinal: 68705000
card: "decompnext2"
no_milestone: "downtime decomp pull"
branch: agent/decompnext2
lane: next
verified: U
evidence: "merged via queue #3038 (commit 4574aa8, 2026-12-12); not verified live"
result: "game.exe FUN_00537230 re-rolls vendor stock when the last player leaves a town (4-minute timer only with other players, 0x3a980 ms); d2d leave_town equals it for single player: clean, no PR candidate. V run emulator 640 cases byte-identical on rerun; earlier no-timer/no-setter claims corrected. Offline, not verified live."
owns:
  - "docs/probes/vendor-restock-2026-12-11.md"
  - "tools/emu/dp2_restock.py"
  - "tools/emu/dp2_restock.expect"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Closes the open vendor-restock flag items of fid-stock-oracle and prnext7.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace doc written and committed
- [x] #2 tools/emu/dp2_restock.py run byte-identical to the expect file
<!-- AC:END -->
