---
id: TASK-74650
title: 'apibuildcur: GET /api/hero/build state names the current plan'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T18:04:00Z'
updated_date: '2026-12-16T20:14:00Z'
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
verified: offline
owns:
  - "internal/watch/pointsapi.go"
  - "internal/watch/pointsapi_planid_test.go"
  - "internal/watch/testdata/contract"
  - "docs/watch-api.md"
result: "merged, not verified live; planId is derived in internal/watch from state.build, so no bot change"
evidence: "go test -short -p 1 ./internal/watch (TestBuildStatePlanID, TestContractShapesHeroBuild); wirecheck.py ; re-checked on main 923986dcb (api-verify): go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ./internal/skilltree ./internal/merc ok, D2_TABLES_DIR=/nonexistent go test -short ./internal/watch ok, wirecheck 14 pinned 0 unpinned; ACs read against code, goldens, docs"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Flutter Builds section (uibuilds) matches road.plan to the plan list by name because /api/plans has no current marker. Additive field on the build state, value from the same desk (BuildDesk in pointsapi.go); if the id lives in bot code (cmd/d2bot/pointswire.go, internal/points), widen owns or cut a bot card and say so. The UI card follows after this card merges.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET /api/hero/build state carries an additive planId (and current plan name) of the plan the hero follows, empty when none or the default; shape goldens and docs/watch-api.md list it; existing paths do not move
- [x] #2 Unit test for a hero with a chosen plan, the default plan and none
<!-- AC:END -->
