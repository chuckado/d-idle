---
id: TASK-62615
title: 'imbuefix2: apply the verifier''s ten changes to the Charsi imbue PR candidate'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T18:08:00Z'
updated_date: '2026-12-15T21:03:00Z'
labels:
  - d2d
  - upstream-pr
milestone: m-18
dependencies: []
priority: medium
ordinal: 59506000
card: "imbuefix2"
branch: agent/imbuefix
lane: next
verified: U
evidence: "merged via queue #2949 (commit 6820e20, 2026-12-11); not verified live"
result: "Fork branch didle/imbue-pr2 (private remote): 18f539fa5 oracle, 62f46e63c fix plus test, on upstream 7d2e71db1. Parent 240 of 300 game lines differ, tip 0; six mutants all fail test_drops; ctest 870 of 871 at each commit (test_outdoor needs game data). Oracle rerun is a TODO for the night window; not live-verified; nothing posted."
owns:
  - "docs/upstream/drafts/imbue-staff-mods.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the independent verifier asked for ten changes to the imbue PR candidate. Done when: the fork branch is rebuilt and pushed privately and the PR text carries the final numbers.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fork branch didle/imbue-pr2: two commits on current upstream, each builds and passes its tests
- [x] #2 Test kills both mutants and the parent; PR text updated with final numbers
<!-- AC:END -->
