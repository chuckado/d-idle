---
id: TASK-74651
title: 'uishotsbuild: the fixture viewer serves /api/hero/build and /api/respec'
status: Queued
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
ordinal: 68884000
card: "uishotsbuild"
branch: agent/uishotsbuild
lane: next
verified: U
owns:
  - "tools/uishots"
exclusive: []
contracts: []
updated_date: '2026-12-16 18:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Flutter Builds section (uibuilds) cannot be shown against the fixture viewer; no Referer means the native app gets the stateful answers, like the characters verbs of uishotschar (TASK-74636, the pattern to follow). Consumer: replay.py twin card uireplaybuild.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/uishots under -scenario ok serves GET /api/hero/build and the POSTs /api/respec and /api/hero/build, stateful (a switch changes the next GET) like the real handlers over a small fake desk; under refuse every POST answers the bot's refusal words (409)
- [ ] #2 Tests in tools/uishots next to fixtures_actions_test.go; a GET with a Referer keeps the frozen page variants
<!-- AC:END -->
