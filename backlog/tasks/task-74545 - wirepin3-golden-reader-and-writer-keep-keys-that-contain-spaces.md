---
id: TASK-74545
title: 'wirepin3: golden reader and writer keep keys that contain spaces'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T05:14:00Z'
updated_date: '2026-12-15T22:39:00Z'
labels:
  - watch
  - chore
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 68820000
card: "wirepin3"
branch: agent/wirepin3
lane: next
verified: offline
evidence: "merged via queue #3326 (commit e40019d, 2026-12-15); not verified live ; re-checked on main 923986dcb (api-verify): go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ./internal/skilltree ./internal/merc ok, D2_TABLES_DIR=/nonexistent go test -short ./internal/watch ok, wirecheck 14 pinned 0 unpinned; ACs read against code, goldens, docs"
owns:
  - "internal/watch/contract_test.go"
  - "internal/watch/testdata/contract/"
exclusive: []
contracts: []
result: "golden reader splits on newline only (writer already wrote one path per line); the loadout rich fixture gains the real sealed key not immune, so both app-loadout goldens pin .sealed.not immune:string. go test -short ./internal/watch, vet and GOOS=windows vet pass. Not verified live (offline test only)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: wirepin2 pinned 238 of 239 paths; the last one has a space in its key and both readers split on whitespace. The ui lane changes ui/tools/wirecheck.py (card to follow from lane-ui); this card is the Go side. Follows wirepin2 (TASK-74519). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the Go golden reader and writer in contract_test.go read and write one path per line, so a key such as .sealed.not immune:string can be pinned
- [x] #2 loadout .sealed.not immune:string has a golden line; D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./internal/watch passes
<!-- AC:END -->
