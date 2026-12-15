---
id: TASK-28412
title: 'decomp61d: second independent verification of the Sand Raider Fire Hit per-swing to-hit fix'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-10T22:00:00Z'
updated_date: '2026-12-10T22:00:00Z'
labels:
  - d2d
  - d2d-measure
milestone: m-18
dependencies: []
priority: medium
ordinal: 28412000
card: "decomp61d"
branch: agent/decomp61d
lane: next
verified: offline
controls: "free: docs only; reads the private fork branch didle/sandraider-firehit, never changes or posts it"
result: "docs/research/decomp61d-fire-hit-verify2-2026-12-10.md: VERIFIED WITH CHANGES. Own game.exe reader (rating read at FUN_0057ec10 entry by a nested FUN_00625480, to-hit forced at 0x57ecd2, the think's state call made) over Sand Raiders 1 to 10 x 3 difficulties x all patterns: 390 applied rolls, 0 violations of A1 until a hit in the swing then S1; natural block (no hook) leaves the bit clear and the rating A1; re-cast, back-to-back and two-unit runs match a per-unit flag cleared at mode start. d2d world tick through the real think, use() and monster_update (instrumented copy): 0 violations in 6 runs incl. blocks. Fix and line rebuilt, named tests pass, test_s1_strike aborts on the old rule and the one-liner; cherry-pick onto upstream main c4a656da1 clean, 16 targeted ctest pass, full ctest not run (host load). Changes before posting: clang-tidy readability-identifier-length fails on a1/s1 in test_s1_strike.cpp (PR tidy job), two stale comments and a wrong FUN name, PR open items. Offline, not verified live"
owns:
  - "docs/research/decomp61d-fire-hit-verify2-2026-12-10.md"
  - "docs/research/data/decomp61d-*"
  - "docs/research/data/d61d_*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp61c built the per-swing Fire Hit fix (fork branch didle/sandraider-firehit 7a6560d34) and the brief requires a second independent verification before the owner is offered an upstream PR. Done when: an own game.exe rating reader, the block case, rebuilt line and fix with tests, the ai.cpp flag plumbing, upstream drift, rebase and PR text are checked, with a verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 own game.exe reader (different hook points, think's preceding call) over rows 1 to 10, three difficulties, all hit patterns, plus re-cast, back-to-back and two-unit runs
- [x] #2 block case with a natural block chance (no hook on FUN_00622720)
- [x] #3 line and fix rebuilt in separate build dirs; named tests and a broader ctest run; test_s1_strike aborts on the old rules
- [x] #4 ai.cpp plumbing read and exercised by a world tick; upstream drift, rebase and PR text checked; verdict in the doc
<!-- AC:END -->
