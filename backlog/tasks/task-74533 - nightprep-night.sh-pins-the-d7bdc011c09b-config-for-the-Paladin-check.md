---
id: TASK-74533
title: 'nightprep: night.sh pins the d7bdc011c09b config for the Paladin check'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T04:54:00Z'
updated_date: '2026-12-15T22:39:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-14
dependencies: []
priority: medium
ordinal: 68813000
card: "nightprep"
branch: agent/nightprep
lane: next
verified: U
evidence: "merged via queue #3321 (commit d554d8e, 2026-12-15); not verified live"
result: "NIGHT_CFG default now d7bdc011c09b (matches release/gates.json and effcfg at origin/main); night_test.sh green; dry runs only, not verified live"
owns:
  - "tools/night.sh"
  - "tools/night_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: night.sh still pinned the old config hash. Done when: default matches gates.json and the test is green.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 NIGHT_CFG default matches release/gates.json and effcfg
- [x] #2 night_test.sh green
<!-- AC:END -->
