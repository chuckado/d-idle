---
id: TASK-16500
title: 'planroad: the plan as a road (status, position, next point, handoff, gold) and one Auto-spend switch on /api/hero/build'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T05:20:00Z'
updated_date: '2026-12-08T05:20:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
dependencies: []
priority: high
ordinal: 735000
card: "planroad"
no_milestone: "card 2 of 7 of the build pages redesign (docs/research/ui-build-pages-review-2026-12-07.md)"
branch: agent/planroad
lane: next
wireframe: n/a
verified: U
owns:
  - "internal/points/autoalloc.go"
  - "internal/points/autoalloc_test.go"
  - "internal/points/buildcards.go"
  - "internal/points/buildcards_test.go"
  - "internal/points/desk.go"
  - "internal/points/plan.go"
  - "internal/points/road.go"
  - "internal/points/road_test.go"
  - "internal/points/sheet.go"
  - "internal/points/store.go"
  - "internal/watch/pointsapi.go"
  - "internal/watch/pointsapi_test.go"
  - "internal/watch/pointsapi_autospend_test.go"
  - "internal/watch/buildcards_test.go"
  - "internal/watch/testdata/buildcards_test.cjs"
  - "internal/watch/testdata/buildcards_dom.txt"
  - "tools/uishots/fixtures_builds.go"
evidence: "go vet and go test -p 1 ./internal/points ./internal/watch ./tools/uishots"
result: "GET /api/hero/build and the points sheet carry road (status, meter, next, road rows, handoff, gold with button state, the one autoSpend switch, waiting) and words; Autopilot and Auto-spend are one switch (Settings.Auto, old files migrated on read, every write keeps the old two fields); stars, pros and cons are no longer emitted (empty lists remain for the old page); no waiting-for-you while the switch is on. Held points show as held. Tests: Paladin, Sorceress, held point, late quest point, migration. Page JS and CSS untouched. NOT verified: a live hero. Known limit: the road lists the rows of BuildInfo.Preview, which the wire cuts at level 30 (cmd/d2bot/autoallocwire.go previewLevels, outside this card), and quest tags are not in the preview rows."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: build pages redesign review problems 1, 5, 7, 11 (docs/research/ui-build-pages-review-2026-12-07.md). Done when: the plan band data is on /api/hero/build, one Auto-spend switch, no stars, pros or cons emitted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 road: status, meter, next, rows, handoff, gold with button, one autoSpend switch, words map; held points shown as held
- [x] #2 Autopilot and Auto-spend merged into one switch, old stored state migrated, old fields kept and marked deprecated
- [x] #3 stars, pros and cons no longer emitted; no waiting-for-you while Auto-spend is on
- [x] #4 tests with Paladin, Sorceress, a held point and a late quest point
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
