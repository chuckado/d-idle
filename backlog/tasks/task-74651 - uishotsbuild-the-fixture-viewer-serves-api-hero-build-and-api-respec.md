---
id: TASK-74651
title: 'uishotsbuild: the fixture viewer serves /api/hero/build and /api/respec'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T18:04:00Z'
updated_date: '2026-12-16T19:16:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-19
dependencies: []
priority: low
ordinal: 68884000
card: "uishotsbuild"
branch: agent/uishotsbuild
lane: next
verified: offline
owns:
  - "tools/uishots"
  - "tools/uishots/fixtures_build.go"
  - "tools/uishots/fixtures_build_test.go"
exclusive: []
contracts: []
result: "merged, not verified live: the fixture viewer serves GET /api/hero/build and POST /api/hero/build, /api/respec over the real points desk (ok: choose locks, respec stores the order; refuse: 409 locked / not_now); a Referer GET keeps the frozen variants"
evidence: "go test -p 1 -count=1 ./tools/uishots (TestBuildFixtureOK, TestBuildFixtureRefuse); go vet ./tools/uishots ; re-checked on main 923986dcb (api-verify): go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ./internal/skilltree ./internal/merc ok, D2_TABLES_DIR=/nonexistent go test -short ./internal/watch ok, wirecheck 14 pinned 0 unpinned; ACs read against code, goldens, docs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Flutter Builds section (uibuilds) cannot be shown against the fixture viewer; no Referer means the native app gets the stateful answers, like the characters verbs of uishotschar (TASK-74636, the pattern to follow). Consumer: replay.py twin card uireplaybuild.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/uishots under -scenario ok serves GET /api/hero/build and the POSTs /api/respec and /api/hero/build, stateful (a switch changes the next GET) like the real handlers over a small fake desk; under refuse every POST answers the bot's refusal words (409)
- [x] #2 Tests in tools/uishots next to fixtures_actions_test.go; a GET with a Referer keeps the frozen page variants
<!-- AC:END -->
