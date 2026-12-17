---
id: TASK-74659
title: 'skilltabapi: pin the tab name in the /api/skills shape and goldens'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T18:35:00Z'
updated_date: '2026-12-16T21:16:00Z'
labels:
  - watch
  - chore
  - lane-api
milestone: m-19
dependencies:
  - TASK-74658
priority: low
ordinal: 68890000
card: "skilltabapi"
branch: agent/skilltabapi
lane: next
verified: offline
owns:
  - "internal/watch/testdata"
  - "internal/watch/skillsapi_test.go"
  - "docs/watch-api.md"
exclusive: []
result: "merged, not verified live. Golden and docs carry trees[].name (fake tables; Paladin page 1 withheld, so skills_paladin.json is unchanged). The real wiring in cmd/d2bot/skillswire.go is outside the api lane: patch in the report."
evidence: "UPDATE=1 go test -p 1 ./internal/watch -run Skills; go test -p 1 ./internal/watch ./internal/skilltree ; re-checked on main 923986dcb (api-verify): go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ./internal/skilltree ./internal/merc ok, D2_TABLES_DIR=/nonexistent go test -short ./internal/watch ok, wirecheck 14 pinned 0 unpinned; ACs read against code, goldens, docs"
contracts:
  - "docs/watch-api.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Depends on skilltabnames (bot lane): add dependencies when it is on main. Additive only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/watch/testdata/skills_paladin.json and skills_sorceress.json (UPDATE=1 go test ./internal/watch -run Skills) and the contract shape carry trees[].name; docs/watch-api.md lists it; existing paths do not move
<!-- AC:END -->
