---
id: TASK-16800
title: 'roadfull: the build preview covers the whole table and tags quest-point entries'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T06:00:00Z'
updated_date: '2026-12-08T06:00:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
dependencies: []
priority: high
ordinal: 736000
card: "roadfull"
no_milestone: "follow-up of planroad (TASK-16500), stacked on agent/planroad"
branch: agent/roadfull
lane: next
wireframe: n/a
verified: U
owns:
  - "cmd/d2bot/autoallocwire.go"
  - "cmd/d2bot/autoallocwire_test.go"
  - "internal/points/autoalloc.go"
  - "backlog/tasks/task-16800 - roadfull-the-build-preview-covers-the-whole-table-and-tags-quest-point-entries.md"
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
evidence: "go vet and go test -p 1 ./cmd/d2bot ./internal/points on the worker host"
result: "BuildInfo.Preview carries every table row (the level 30 cut is gone) and each skill entry carries quest (omitted for level points) from the table. Additive, class-agnostic. Test covers Paladin, Sorceress and tables beyond level 30, and the payload size. NOT verified: a live hero."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the planroad road must reach the end of every table and mark quest points. Done when: preview rows are complete and quest-tagged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 preview not cut at level 30, payload size checked
- [x] #2 quest tags on preview skill entries, tests for Paladin, Sorceress and a table beyond 30
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
