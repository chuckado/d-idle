---
id: TASK-40710
title: 'decomp71: per-skill cap when spending a skill point, game.exe vs d2d vs bot'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T19:00:00Z'
updated_date: '2026-12-10T19:30:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4071000
card: "decomp71"
no_milestone: "blocks the class audits and the build lint (B8); a one-off decomposition"
branch: agent/decomp71
lane: next
verified: U
owns:
  - "docs/research/decomp71-skill-cap-2026-12-10.md"
  - "tools/emu/sk71_cap.py"
  - "tools/emu/sk71_d2d.cpp"
  - "tools/emu/sk71_build.sh"
  - "tools/emu/sk71_run.sh"
  - "tools/emu/sk71_tables.py"
exclusive: []
contracts: []
evidence: "tools/emu/sk71_run.sh: game.exe FUN_0054bd90 (packet 0x3b handler) run from its entry for 2,169 cases (7 skills, n 0..20 points held, clvl around reqlevel+n, prerequisites on/off) vs d2d's real rules::can_learn: 0 mismatches; the bot's rule ported: 378"
result: "game.exe 1.14d enforces the per-skill cap on the server: a point is accepted only when clvl >= reqlevel + points held (FUN_00644750 + FUN_006447d0 / FUN_00644920, the same rule greys the client icon FUN_004ac200); prerequisites (>= 1 point) are in FUN_006447d0. d2d matches (0 of 2,169, V run): no deviation, no PR candidate. Our bot is wrong (skilltree.go:165, agency/validate.go:56, points_test.go:150, docs/points.md:34); 12 of 71 shipped plan tables break the rule; B8 lint semantics in the doc. Verified under the emulator on the worker host; no live game."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Decompose the skill-point spend of game.exe 1.14d (packet 0x3b handler and the client greying), run it from its real entry, compare with d2d's can_learn and our bot, give the build lint rule.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 The handler and its checks are read and the exact comparison run under the emulator (2,169 cases)
- [x] #2 d2d and the bot compared; deviations, bot findings and the B8 lint rule listed; no PR candidate
- [x] #3 The count of shipped plan tables that break the rule
<!-- AC:END -->
