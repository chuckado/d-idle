---
id: TASK-74650
title: 'apibuildcur: GET /api/hero/build state names the current plan'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T18:04:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-19
dependencies: []
priority: low
ordinal: 68883000
card: "apibuildcur"
branch: agent/apibuildcur
lane: next
verified: U
owns:
  - "internal/watch/pointsapi.go"
  - "internal/watch/testdata/contract"
  - "docs/watch-api.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Flutter Builds section (uibuilds) matches road.plan to the plan list by name because /api/plans has no current marker. Additive field on the build state, value from the same desk (BuildDesk in pointsapi.go); if the id lives in bot code (cmd/d2bot/pointswire.go, internal/points), widen owns or cut a bot card and say so. The UI card follows after this card merges.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 GET /api/hero/build state carries an additive planId (and current plan name) of the plan the hero follows, empty when none or the default; shape goldens and docs/watch-api.md list it; existing paths do not move
- [ ] #2 Unit test for a hero with a chosen plan, the default plan and none
<!-- AC:END -->
