---
id: TASK-69134
title: 'elverify: independent verification of the El slot numbers PR candidate'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T02:44:00Z'
updated_date: '2026-12-12T03:09:00Z'
labels:
  - docs
  - research
milestone: m-18
dependencies: []
priority: medium
ordinal: 68714000
card: "elverify"
branch: agent/elverify
lane: next
verified: U
result: "PASS WITH CHANGES: game.exe gives every El slot El1's numbers (mask 0x40 + slot at 0x5a525c, El1 group 0x653bbc) and skips a chance of 0 (0x5a521d), V read; a fresh seed-11 overlay run equals all 867 test rows, and a table-only check fits El1 numbers + chance 0 never on 963 of 963 rows; drain records 2,605 of 2,605 on a new case set; mutants: chance-0 revert and slot off-by-one survive the candidate test (no chance-0 row; no typed El3 in 1.14d), own-numbers fails 64; pr_guard 4 FAIL on the scratch commit, 0 without; ctest 858 passed, 0 failed, 14 skipped (libs rebuilt, app not). Fixes on private branch didle/el-slot-numbers-r2 faf7bc149 (10 chance-0 rows: the revert now fails 10 of 877; el_rows.py check mode; monsters.md line; scratch commit dropped); owner: author identity, 3-line bodies, PR template. Not verified live (offline oracle)."
partial: true
partial_reason: "box 3: the slot off-by-one mutant cannot fail on 1.14d data (no typed El3 row); El3 rests on the read"
owns:
  - "docs/probes/el-slot-numbers-verification-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the El slot numbers fork branch needs an independent verifier before the owner is asked to post it. Done when: the verification doc carries a verdict with V/U tags.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 FUN_005a4f50 and FUN_006538a0 read independently and every d2d user of the El rows checked
- [x] #2 differential rerun from scratch with a new seed, plus a table-only check
- [ ] #3 three mutations each fail the test (two survive the candidate's test: see doc section 3; on r2 the chance-0 one fails)
- [x] #4 rebase check, full ctest and pr_guard run
- [x] #5 commit hygiene and PR claims listed, verdict written
<!-- AC:END -->
