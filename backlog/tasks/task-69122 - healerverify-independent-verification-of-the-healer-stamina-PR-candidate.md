---
id: TASK-69122
title: 'healerverify: independent verification of the healer stamina PR candidate'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T00:45:00Z'
updated_date: '2026-12-15T21:12:00Z'
labels:
  - docs
  - research
milestone: m-18
dependencies: []
priority: medium
ordinal: 68704000
card: "healerverify"
branch: agent/healerverify
lane: next
verified: U
evidence: "merged via queue #3033 (commit 815d1a9, 2026-12-12); not verified live"
result: "PASS WITH CHANGES: game.exe FUN_00578d30 refills stamina (V read), differential reproduced from scratch seeds 1/7/4242 (11968/11896/11960 before, 0 after, cmp identical), 4 mutants fail, pr_guard 0/0; two fix-up commits local on the container (oracle rename + docstring, stale comments); full ctest 858 passed, 0 failed, 14 skipped; author identity and PR template left to the owner. Not verified live (offline oracle)."
owns:
  - "docs/probes/healer-stamina-verification-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 FUN_00578d30 read independently and every d2d caller of rules::heal checked
- [x] #2 differential rerun from scratch, seeds 1, 7 and a third
- [x] #3 three mutations each fail the test
- [x] #4 rebased on current upstream main, full ctest and pr_guard run
- [x] #5 commit hygiene and PR claims listed, verdict written
<!-- AC:END -->
