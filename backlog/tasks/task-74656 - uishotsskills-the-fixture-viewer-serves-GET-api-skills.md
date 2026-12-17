---
id: TASK-74656
title: 'uishotsskills: the fixture viewer serves GET /api/skills'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T18:34:00Z'
updated_date: '2026-12-16T20:14:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-19
dependencies: []
priority: low
ordinal: 68887000
card: "uishotsskills"
branch: agent/uishotsskills
lane: next
verified: offline
owns:
  - "tools/uishots"
exclusive: []
contracts: []
result: "merged, not verified live (fixture viewer). The route was already mounted (mountSkills in fixtures_skills.go, serve.go) with the real SkillsRoutes handler over a fake View, class chosen by the viewer class arg; this card adds the missing test."
evidence: "go vet ./tools/uishots/ && go test -p 1 ./tools/uishots/ (TestSkillsFixture: Paladin, Sorceress, unknown class falls back to Paladin; page route 200) ; re-checked on main 923986dcb (api-verify): go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ./internal/skilltree ./internal/merc ok, D2_TABLES_DIR=/nonexistent go test -short ./internal/watch ok, wirecheck 14 pinned 0 unpinned; ACs read against code, goldens, docs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: uiskills (TASK-74649) shows the hero's skill trees from GET /api/skills, but neither tools/uishots nor ui/tools/replay.py serves it, so there are no screenshots of the block. Consumer: replay.py twin card uireplayskills. Golden data exists: internal/watch/testdata/skills_paladin.json and skills_sorceress.json.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/uishots serves GET /api/skills (the real handler over a fake skilltree.View for a Paladin and a Sorceress hero, same pattern as the other fixture routes), for the native app and for page requests
- [x] #2 Test next to the other uishots fixture tests
<!-- AC:END -->
