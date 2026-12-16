---
id: TASK-74644
title: 'mercfieldsapi: pin the new /api/merc fields in the wire shape'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T17:48:00Z'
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
verified: U
owns:
  - "internal/watch/testdata/contract"
  - "docs/watch-api.md"
exclusive: []
contracts: []
updated_date: '2026-12-16 19:16'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: after mercfieldsbot (the bot card) adds name, level, life and maxLife to watch.merc/1, the shape goldens must promise them so the UI's wirecheck can pin the paths. Depends on mercfieldsbot: add dependencies when it is on main. Names follow the hero's style (maxLife). The UI card mercfieldsui reads them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A shape golden for GET /api/merc exists or is extended with .name, .level, .life, .maxLife (only if they are on the wire, tagged omitempty) and docs/watch-api.md lists them; python3 -I ui/tools/wirecheck.py stays green
- [ ] #2 Additive only; existing paths do not move
<!-- AC:END -->
