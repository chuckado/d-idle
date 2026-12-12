---
id: TASK-74333
title: 'act2nav: offline plan rows for every Act 2 destination (corpus sample, walk and teleport)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T18:34:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: medium
ordinal: 68725000
card: "act2nav"
no_milestone: "tests only, no bot change"
branch: agent/act2nav
lane: next
verified: U
controls: TODO
owns:
  - "internal/nav/act2plan_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tests only; no bot behaviour change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Plan rows over the committed corpus sample for Act 2 levels, Paladin (walk) and Sorceress (teleport)
- [ ] #2 Mutation of the planner makes the rows fail (shown, reverted)
- [ ] #3 Inventory with MISSING recordings written
<!-- AC:END -->
