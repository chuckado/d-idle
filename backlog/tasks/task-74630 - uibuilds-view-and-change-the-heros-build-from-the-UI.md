---
id: TASK-74630
title: 'uibuilds: view and change the hero''s build from the UI'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T16:49:00Z'
updated_date: '2026-12-16T18:47:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: high
ordinal: 68876000
card: "uibuilds"
branch: agent/uibuilds
lane: next
verified: U
owns:
  - "ui/lib/panels/builds.dart"
  - "ui/lib/state/panel_models.dart"
  - "ui/lib/panels/shell.dart"
  - "ui/lib/app.dart"
  - "ui/lib/data"
  - "ui/test"
exclusive: []
contracts: []
result: "Builds section in the sidebar (shell.dart) with the panel ui/lib/panels/builds.dart and BuildsDesk (panel_models.dart): current plan and status, plan skill list (points so far of total), plan catalogue of the hero class, Change with a yes/no ask; chosen plan = POST /api/respec (spend from the bot switch line), none = POST /api/hero/build; refusals verbatim. Widget tests ok and refuse against fixtures. app.dart gets the one-line entry (hot file, applied by the lane lead as integrator). Merged-not-verified-live: not run against a live bot."
evidence: "flutter test test/builds_test.dart test/shell_test.dart + golden tests (linux and macOS regenerated); NOT verified live; wire gaps in the report"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner report 2026-12-16: changing and viewing builds from the UI is missing. Facts to check first: the web Plan page and its API exist (internal/watch/planapi.go, heroplan.go, docs/builds-catalog.md, docs/builder.md, the planswitch cards 74321 planswitchdrill and planrespecgold); the Flutter app has no builds panel (ls ui/lib/panels). Plan switch uses the free Akara respec token first, then paid respec (owner 2026-12-08); gear stays player-only; a player-chosen switch is the player's act. Hot files untouched. Do after uichars or in parallel only if the owner says: one UI worker at a time.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A Builds section (or a Hero sub-view) shows the current build and plan and the catalog, and lets the player change it through the existing plan routes, refusals in the bot's words
- [x] #2 Tested against the fixture scenarios ok and refuse; if a needed field or verb is missing on the wire, the report names it (endpoint, JSON path) for an api card
<!-- AC:END -->
