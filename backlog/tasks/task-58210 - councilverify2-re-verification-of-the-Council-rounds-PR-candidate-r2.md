---
id: TASK-58210
title: >-
  councilverify2: re-verification of the Council rounds PR candidate (r2, fork
  branch council-rounds-pr2)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T12:00:00Z'
updated_date: '2026-12-15T20:56:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 58210000
card: "councilverify2"
no_milestone: "verification of an upstream PR candidate"
branch: agent/councilverify2
result: "PASS WITH CHANGES (text only) on r2 874a1cc0d: derived-state oracle from FUN_00543a30 reproduces all 211 expect rows; fresh d2d build: after 0, parent 353, r1 9 (noland), mutants 40/69/309/69/96/252; game drop returns 0 exactly on no spot (FUN_00555da0), same as Loot::put; Cube-landed rule not pinned by a row (M6 0). Changes: refresh mutant table, single writer of flail_dropped, wording. Offline (emulator and d2d test on the worker host), not verified live"
lane: next
verified: U
evidence: "merged via queue #2903 (commit 1c74513, 2026-12-11); not verified live"
owns:
  - "docs/probes/council-rounds-reverification-2026-12-11.md"
  - "docs/probes/data/councilverify2/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus re-verifier for the Council rounds PR candidate after councilfix (draft r2, private fork branch didle/council-rounds-pr2 tip 874a1cc0d): PASS / PASS WITH CHANGES / FAIL, with the C1 (landed flails) change checked. Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 game-side oracle re-run from the real entry with derived record state (all, closed, noland) and compared with the branch's expect file
- [x] #2 d2d before/after and mutants re-run from a fresh build of the branch on the worker host
- [x] #3 the landed check (FUN_00559a30's return vs Loot::put) read on both sides
- [x] #4 verdict written with evidence lines
<!-- AC:END -->
