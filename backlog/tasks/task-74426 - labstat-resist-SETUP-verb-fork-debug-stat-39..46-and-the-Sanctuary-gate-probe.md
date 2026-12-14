---
id: TASK-74426
title: 'labstat: resist SETUP verb (fork debug stat 39..46) and the Sanctuary gate probe'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T00:27:00Z'
labels:
  - d2d
  - probe
dependencies: []
priority: medium
ordinal: 68752000
card: "labstat"
no_milestone: "probe of the act 2 gate"
branch: agent/labstat
lane: next
verified: U
controls: TODO
owns:
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/setup_test.go"
  - "tools/provingground/scenarios/labstat.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "docs/probes/labstat-2026-12-13.md"
  - "docs/cheats.md"
exclusive:
  - "fork-branch:didle/labstat-ext"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 fork: debug stat accepts resist ids 39..46, range checked, test, pushed
- [ ] #2 pre.resists SETUP verb, logged, tested on two classes
- [ ] #3 Proving Ground probe: Sanctuary row available with resists 30, not with 0
- [ ] #4 docs/probes/labstat-2026-12-13.md and docs/cheats.md section
<!-- AC:END -->
