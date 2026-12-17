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
  - lane-lab
dependencies: []
priority: medium
ordinal: 68752000
card: "labstat"
no_milestone: "probe of the act 2 gate"
branch: agent/labstat
lane: next
verified: U
partial: true
partial_reason: "the farm picker does not show the Sanctuary gate verdict (Tal Rasha Tomb 1 outranks it; XP fallback); needs a bot log line, see docs/probes/labstat-2026-12-13.md"
result: "Fork verb debug stat 39..46 (didle/labstat-ext 0ae2d3b9, tag tyraeldoor-labstat, pushed) verified live by d2drill probe, C++ test not built. pre.resists SETUP verb with test. Probe rows labstat.sanctuary.resist30 and resist0 GREEN as setup proof only, verdict not asserted. Finding: an untouched Seven Tombs word fails the gate closed. CHEATED, mechanics only."
controls: TODO
owns:
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/setup_test.go"
  - "tools/provingground/scenarios/labstat.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/tiers.json"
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
- [x] #1 fork: debug stat accepts resist ids 39..46, range checked, test, pushed
- [x] #2 pre.resists SETUP verb, logged, tested on two classes
- [ ] #3 Proving Ground probe: Sanctuary row available with resists 30, not with 0
- [x] #4 docs/probes/labstat-2026-12-13.md and docs/cheats.md section
<!-- AC:END -->
