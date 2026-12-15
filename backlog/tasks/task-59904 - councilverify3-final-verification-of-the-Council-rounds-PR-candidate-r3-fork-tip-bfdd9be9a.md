---
id: TASK-59904
title: >-
  councilverify3: final verification of the Council rounds PR candidate (r3,
  fork tip bfdd9be9a)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T15:19:00Z'
updated_date: '2026-12-15T20:59:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 59502000
card: "councilverify3"
no_milestone: "verification of an upstream PR candidate"
branch: agent/councilverify3
lane: next
verified: U
evidence: "merged via queue #2924 (commit 35bd62a, 2026-12-11); not verified live"
result: "PASS WITH CHANGES on r3 bfdd9be9a: oracle 211/211 identical to the expect file; fresh d2d build 0 mismatches, parent 353, r1 9, mutants M1 40 M2 69 M3 309 M4 69 M5 96 M7 252, M6 0 only in the wanted-but-no-room reading (strict landed-only 72); disassembly confirms the Cube result is unused (0x5bbcf3, 0x5bbd23); R2 single writer, red on the r2 header. Changes: oracle script must ship in the PR (upstream AGENTS.md), rebase (tests/CMakeLists.txt conflict; rebased build 0 mismatches), 3-line commit bodies, PR template. Offline (emulator and d2d tests on the worker host), not verified live"
owns:
  - "docs/probes/council-rounds-final-verification-2026-12-11.md"
  - "docs/probes/data/councilverify3/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus final verifier for the Council rounds PR candidate r3 (fork tip bfdd9be9a, docs agent/councilfix3 641a84bce). Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 oracle re-run from FUN_00543a30 and compared with the r3 expect file
- [x] #2 fresh d2d builds: tip, parent, r1, r2-red, mutants
- [x] #3 M6 rule read in the disassembly; R2 single writer checked
- [x] #4 draft text, trailers and rebase onto current upstream main checked; verdict written
<!-- AC:END -->
