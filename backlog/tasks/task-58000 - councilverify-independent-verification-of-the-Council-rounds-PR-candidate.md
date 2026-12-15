---
id: TASK-58000
title: 'councilverify: independent verification of the Council rounds PR candidate'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-11T08:00:00Z'
updated_date: '2026-12-11T08:00:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 58000000
card: "councilverify"
no_milestone: "verification of an upstream PR candidate"
branch: agent/councilverify
result: "PASS WITH CHANGES: oracle rebuilt from the game's own record factory, first-join, closer, carry test and superunique test gives the same 161 rows; 1029 three-player rows match the rule; fresh d2d build: before 241, after 0, mutants 35/57/204 (+ own 57/81). Change C1: count landed flails (Loot::put returns false on no room) before closing the flail round. Offline (emulator and d2d test on the worker host), not verified live"
lane: next
verified: U
evidence: "merged via queue #2891 (commit 0657444, 2026-12-11); not verified live"
owns:
  - "docs/probes/council-rounds-verification-2026-12-11.md"
  - "docs/probes/data/councilverify/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier for prnext3 (task #2887, fork branch didle/council-rounds-pr tip 1c2249909): PASS / PASS WITH CHANGES / FAIL. Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 oracle re-run with the record from the game's own factory and first-join path, the real carry test and the real superunique test
- [x] #2 d2d before/after and mutants re-run from a fresh build on the worker host
- [x] #3 multi-player model (d2d split levels vs game.exe's player list) and the single-player case checked
- [x] #4 verdict written with evidence lines
<!-- AC:END -->
