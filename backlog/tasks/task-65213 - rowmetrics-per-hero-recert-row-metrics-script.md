---
id: TASK-65213
title: 'rowmetrics: per-hero recert row metrics script'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T20:40:00Z'
updated_date: '2026-12-15T21:06:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 64604000
card: "rowmetrics"
result: "tools/provingground/rowmetrics.py (python3 -I, stdlib) turns a recert run folder or night folder into the per-hero metrics table or --json; 6112 fixture test matches the docs (clvl 17, 329,416 XP, Blood Moor 575 min / 3,349 XP at clvl 13+, closed-on-potions 839 vs 821 min); morning.sh prints a pointer per row. Offline only, not verified live."
no_milestone: "tooling"
branch: agent/rowmetrics
lane: next
verified: U
evidence: "merged via queue #2974 (commit 784ed30, 2026-12-11); not verified live"
owns:
  - "tools/provingground/rowmetrics.py"
  - "tools/provingground/rowmetrics_test.sh"
  - "tools/provingground/testdata/rowmetrics"
  - "tools/morning.sh"
  - "tools/ci/check.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rowmetrics.py prints the per-hero metrics table and --json from a run folder
- [x] #2 fixture test reproduces seed 6112 numbers (rowmetrics_test.sh)
- [x] #3 morning.sh prints a pointer per row
<!-- AC:END -->
