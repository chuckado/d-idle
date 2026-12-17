---
id: TASK-11510
title: 'navexec2: fix the executor failures the transition coverage gate found'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T21:00:00Z'
updated_date: '2026-12-07T23:00:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 734400
card: "navexec2"
no_milestone: "owner-approved nav rebuild (nav-root-cause-2026-12-07): fix the executor:<class> pairs of TestTransitionCoverage"
branch: agent/navexec2
lane: next
verified: U
ship: on
owns:
  - "internal/nav/"
  - "docs/nav-executor-coverage.md"
evidence: "offline only: go test -p 1 -run TestTransitionCoverage ./internal/nav/ on the committed 20-seed sample, before and after per act"
result: "TestTransitionCoverage on the 20-seed sample: executor failures 292 to 132 (acts 1..5: 50/26/106/13/97 to 39/15/38/8/32), walkable share 88.3 to 89.7 %, per act 94.7/94.1/80.3/62.9/90.5 to 95.2/94.5/81.7/64.7/95.6. Fixes: mouth gate lets a hero out of and past a read trigger area (no_path 86 to 2), stuck-ladder wall-corner nudge (other 108 to 71), no_link reason for seed-dependent rows with no map link (no_exit 23 to 1), gate takes 2 seeds under -race. 142 newly arriving pairs in coverage-baseline.json; no allow-list, gate not relaxed. Remaining: stuck at corners 71, long Act 5 walks 38 (240 s budget), cut_off 20 (needs a recorded map). Offline only, NOT verified live. Build-specific: none (trigger areas and grids are map data)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TestTransitionCoverage (navcorpus) found about 370 pairs of 12,487 where the map allows the walk and the executor fails (executor:<class>). Done when: the failures are grouped by class and transition, the top classes are fixed in the nav code and transition data (class-agnostic, data over code), each with a regression test on corpus seeds, the baseline lists only pairs that now arrive, and the classes that remain are named with their reason.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 failures grouped by executor class and transition (docs/nav-executor-coverage.md), before and after per act
- [x] #2 the top classes fixed with a regression test each on corpus seeds; baseline updated only with pairs that arrive
- [x] #3 remaining classes listed with their reason
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
