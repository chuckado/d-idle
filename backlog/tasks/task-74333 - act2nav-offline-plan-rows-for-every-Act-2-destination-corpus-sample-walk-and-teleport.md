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
  - lane-bot
dependencies: []
priority: medium
ordinal: 68725000
card: "act2nav"
no_milestone: "tests only, no bot change"
branch: agent/act2nav
lane: next
verified: U
controls: TODO
result: "Offline only, not verified live. internal/nav/act2plan_test.go: 4 tests over the committed 20-seed sample; Paladin walk and Sorceress teleport plan rows for town NPCs, sewers, halls, maggot, claw viper, palace, canyon, true tomb, arcane; routes; waypoint slots. 4 mutations fail it. Walks needing doors (Maggot, tombs) are U: the sample has no door objects. Class-specific data: the movement profile only."
owns:
  - "internal/nav/act2plan_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-14 20:11'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tests only; no bot behaviour change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Plan rows over the committed corpus sample for Act 2 levels, Paladin (walk) and Sorceress (teleport)
- [x] #2 Mutation of the planner makes the rows fail (shown, reverted)
- [x] #3 Inventory with MISSING recordings written
<!-- AC:END -->
