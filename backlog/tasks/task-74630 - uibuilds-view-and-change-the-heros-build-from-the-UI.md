---
id: TASK-74630
title: 'uibuilds: view and change the hero''s build from the UI'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T16:49:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: high
ordinal: 68876000
card: "uibuilds"
lane: next
verified: U
owns:
  - "ui/lib/panels/builds.dart"
  - "ui/lib/state/panel_models.dart"
  - "ui/lib/panels/shell.dart"
  - "ui/lib/data"
  - "ui/test"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner report 2026-12-16: changing and viewing builds from the UI is missing. Facts to check first: the web Plan page and its API exist (internal/watch/planapi.go, heroplan.go, docs/builds-catalog.md, docs/builder.md, the planswitch cards 74321 planswitchdrill and planrespecgold); the Flutter app has no builds panel (ls ui/lib/panels). Plan switch uses the free Akara respec token first, then paid respec (owner 2026-12-08); gear stays player-only; a player-chosen switch is the player's act. Hot files untouched. Do after uichars or in parallel only if the owner says: one UI worker at a time.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A Builds section (or a Hero sub-view) shows the current build and plan and the catalog, and lets the player change it through the existing plan routes, refusals in the bot's words
- [ ] #2 Tested against the fixture scenarios ok and refuse; if a needed field or verb is missing on the wire, the report names it (endpoint, JSON path) for an api card
<!-- AC:END -->
