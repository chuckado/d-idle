---
id: TASK-74659
title: 'skilltabapi: pin the tab name in the /api/skills shape and goldens'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T18:35:00Z'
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
verified: U
owns:
  - "internal/watch/testdata"
  - "docs/watch-api.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Depends on skilltabnames (bot lane): add dependencies when it is on main. Additive only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 internal/watch/testdata/skills_paladin.json and skills_sorceress.json (UPDATE=1 go test ./internal/watch -run Skills) and the contract shape carry trees[].name; docs/watch-api.md lists it; existing paths do not move
<!-- AC:END -->
