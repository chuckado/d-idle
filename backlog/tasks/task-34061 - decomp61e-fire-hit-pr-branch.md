---
id: TASK-34061
title: 'decomp61e: Sand Raider Fire Hit upstream PR branch after the second verification'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-10T23:00:00Z'
updated_date: '2026-12-10T23:00:00Z'
labels:
  - d2d
  - d2d-measure
milestone: m-18
dependencies: []
priority: medium
ordinal: 34061000
card: "decomp61e"
branch: agent/decomp61e
lane: next
verified: offline
controls: "free: docs only; the fork change is on the private fork branch didle/sandraider-firehit-pr, never posted upstream"
result: "Fork branch didle/sandraider-firehit-pr 0bedda797 (one commit on upstream main c4a656da1, pushed to the private remote): tidy names (a1_rating, s1_rating), the FUN_005caf08 cite fixed to FUN_005cae40 0x5caf08, two stale comments updated, new test_fire_hit_swing (real Sand Raider 7 data through think, use() and monster_update; fails when the set-on-hit line is mutated). 15 ctest pass (s1_strike, fire_hit_swing, monster_ai, think_looks, game_missiles, seq_rate, sequence_cut, skill_strike, elemental_beast_strike, monster_thinks, monsters, game_rules, act2_search, den_party, combat); clang-tidy clean on the changed files; full ctest not run (host load 50+). PR text updated (dodge/avoid item closed). Offline, not verified live, nothing posted"
owns:
  - "docs/upstream/drafts/sandraider-fire-hit.md"
exclusive:
  - "fork-branch:didle/sandraider-firehit-pr"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp61d verified the Fire Hit fix with changes. Done when: a new fork branch on upstream main carries the fix with the tidy names, the corrected comments and a world-tick test, the affected tests pass, and the PR text is updated; nothing is posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fork branch on upstream main: tidy names, comment fixes, world-tick test, pushed to the private remote
- [x] #2 affected ctest set passes; clang-tidy clean on the changed files
- [x] #3 PR text updated (open items closed with evidence)
<!-- AC:END -->
