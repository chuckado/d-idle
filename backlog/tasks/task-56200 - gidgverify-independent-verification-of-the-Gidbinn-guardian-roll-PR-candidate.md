---
id: TASK-56200
title: 'gidgverify: independent verification of the Gidbinn guardian roll PR candidate'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-11T05:30:00Z'
updated_date: '2026-12-11T05:30:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 56200000
card: "gidgverify"
no_milestone: "verification of an upstream PR candidate"
branch: agent/gidgverify
result: "PASS WITH CHANGES: per seed from the game seed state, the patched d2d makes the same guardian (kind, mod ids, pack) as game.exe in 450 of 450 oracle rows, parent 0 of 450; test should go per seed and the draft limits bullet be corrected. Offline (emulator data re-analysed, d2d built and run on the worker host), not verified live"
lane: next
verified: U
evidence: "merged via queue #2867 (commit 9649d51, 2026-12-11); not verified live"
owns:
  - "docs/probes/gidbinn-guardian-verification-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier for prnext2 (task-55400, fork branch didle/gidbinn-pack-pr tip c099fb929): PASS / PASS WITH CHANGES / FAIL. Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 entry path read from the timer FUN_005b9a30 to FUN_005a0c00
- [x] #2 per-seed check of the rule on the oracle's recorded seeds
- [x] #3 d2d tip re-run seed by seed from the game's own seed state
- [x] #4 verdict written with evidence lines
<!-- AC:END -->
