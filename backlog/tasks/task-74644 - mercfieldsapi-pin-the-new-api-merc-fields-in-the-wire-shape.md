---
id: TASK-74644
title: 'mercfieldsapi: pin the new /api/merc fields in the wire shape'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T17:48:00Z'
updated_date: '2026-12-16T19:50:00Z'
labels:
  - watch
  - chore
  - lane-api
milestone: m-19
dependencies:
  - TASK-74643
priority: low
ordinal: 68879000
card: "mercfieldsapi"
branch: agent/mercfieldsapi
lane: next
verified: offline
owns:
  - "internal/watch/testdata/contract"
  - "internal/watch/mercapi.go"
  - "internal/watch/mercapi_test.go"
  - "internal/watch/testdata"
  - "docs/watch-api.md"
  - "docs/merc-revive.md"
exclusive: []
contracts:
  - "docs/watch-api.md"
result: "merged, not verified live: GET /api/merc sends name, level, lifePct, kind (additive, omitted for state none); only additions in the existing merc goldens"
evidence: "go test -p 1 ./internal/watch ./internal/merc; python3 -I ui/tools/wirecheck.py (14 pinned, 0 unpinned) ; re-checked on main 923986dcb (api-verify): go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ./internal/skilltree ./internal/merc ok, D2_TABLES_DIR=/nonexistent go test -short ./internal/watch ok, wirecheck 14 pinned 0 unpinned; ACs read against code, goldens, docs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: after mercfieldsbot (the bot card) adds name, level, life and maxLife to watch.merc/1, the shape goldens must promise them so the UI's wirecheck can pin the paths. Depends on mercfieldsbot: add dependencies when it is on main. lifePct is 0 to 100 and is sent as 0 for a dead merc. The UI card mercfieldsui reads them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET /api/merc carries .name, .level, .lifePct, .kind (omitempty; lifePct a pointer so 0 for a dead merc is sent), goldens merc_view_* and merc_view_fields_* hold them, and docs/watch-api.md lists them; python3 -I ui/tools/wirecheck.py stays green
- [x] #2 Additive only; existing paths do not move
<!-- AC:END -->
