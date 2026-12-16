---
id: TASK-74656
title: 'uishotsskills: the fixture viewer serves GET /api/skills'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T18:34:00Z'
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
verified: U
owns:
  - "tools/uishots"
exclusive: []
contracts: []
updated_date: '2026-12-16 19:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: uiskills (TASK-74649) shows the hero's skill trees from GET /api/skills, but neither tools/uishots nor ui/tools/replay.py serves it, so there are no screenshots of the block. Consumer: replay.py twin card uireplayskills. Golden data exists: internal/watch/testdata/skills_paladin.json and skills_sorceress.json.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/uishots serves GET /api/skills (the real handler over a fake skilltree.View for a Paladin and a Sorceress hero, same pattern as the other fixture routes), for the native app and for page requests
- [ ] #2 Test next to the other uishots fixture tests
<!-- AC:END -->
