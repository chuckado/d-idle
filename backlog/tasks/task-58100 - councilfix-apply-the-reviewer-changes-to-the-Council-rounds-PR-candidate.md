---
id: TASK-58100
title: 'councilfix: apply the reviewer changes to the Council rounds PR candidate'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T09:00:00Z'
updated_date: '2026-12-15T20:56:00Z'
labels:
  - docs
  - readonly
  - lane-lab
dependencies: []
priority: medium
ordinal: 58100000
card: "councilfix"
no_milestone: "upstream PR candidate, reviewer changes"
branch: agent/councilfix
result: "C1-C5 applied on fork branch didle/council-rounds-pr2 (landed flails close the flail round; dead Death fields dropped; text fixes in the draft). d2d test_council_rounds on 211 rows (161 original + 47 cursor-flail + 3 noland rows from the reviewer's oracle, re-run here): parent 353 mismatching deaths, earlier revision 9, now 0. Offline (emulator and d2d test on the worker host), not verified live; re-verification requested"
lane: next
verified: U
evidence: "merged via queue #2898 (commit c48a918, 2026-12-11); not verified live"
owns:
  - "docs/upstream/drafts/council-rounds.md"
  - "docs/research/prnext3-council-rounds-2026-12-11.md"
  - "tools/emu/cf_council.py"
  - "tools/emu/cf_run.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Apply the councilverify changes C1-C5 to the Council rounds upstream PR candidate (fork branch didle/council-rounds-pr2, private remote only). Done when the draft is updated and merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 C1 landed flails close the flail round; noland rows added; d2d test fails on the old code
- [x] #2 C2-C5 text and dead fields fixed
- [x] #3 d2d test re-run with D2_REQUIRE_DATA=1: 0 mismatches
<!-- AC:END -->
