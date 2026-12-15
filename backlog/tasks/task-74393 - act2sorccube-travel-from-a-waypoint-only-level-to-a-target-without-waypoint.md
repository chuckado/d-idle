---
id: TASK-74393
title: 'act2sorccube: travel from a waypoint-only level to a target without waypoint'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T20:10:00Z'
updated_date: '2026-12-15T21:25:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: medium
ordinal: 68742000
card: "act2sorccube"
no_milestone: "act 2 follow-up"
branch: agent/act2-sorccube
lane: next
verified: U
evidence: "merged via queue #3197 (commit efe113a, 2026-12-13); not verified live"
owns:
  - "internal/bot/goal.go"
  - "internal/bot/waypoints_test.go"
  - "docs/probes/act2-sorccube-2026-12-13.md"
exclusive: []
contracts: []
result: "wpHub in internal/bot/goal.go; unit test; drill.act2.cube Sorceress+Paladin seed 11 GREEN, stranded path not re-hit live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cube chunk parked: no route 74 to 60. Done when drill.act2.cube is green for both.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 travelTo leaves a waypoint-only level through a hub waypoint (unit test)
- [x] #2 drill.act2.cube Sorceress and Paladin seed 11 on the Tyrael-door build
<!-- AC:END -->
