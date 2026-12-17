---
id: TASK-14300
title: 'uisetup: Setup page and one first-run flow (game check, name, class, plan, mode, Start; side help)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T23:00:00Z'
updated_date: '2026-12-07T23:00:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 737000
card: "uisetup"
wireframe: n/a
no_milestone: "card 3 of the wireframe build order (docs/research/ui-audit-2026-12-07.md, findings 7 and 8; ADR 0034)"
branch: agent/uisetup
lane: next
verified: U
owns:
  - "internal/watch/web/characters.js"
  - "internal/watch/web/characters.css"
  - "internal/watch/web/characters.json"
  - "internal/watch/web/onboarding.js"
  - "internal/watch/web/onboarding.css"
  - "internal/watch/web/panels/onboarding/**"
  - "internal/watch/charactersui_test.go"
  - "internal/watch/testdata/onboarding_tour_test.cjs"
  - "tools/uishots/setupcheck.py"
exclusive: []
contracts: []
evidence: "go vet + go test -p 1 ./internal/watch ./tools/uishots at nice 19 on the worker host: ok (node stub-DOM test walks the five steps, create body, plan pick posted after the hero plays, Back, Escape, game-not-ready). tools/uishots/setupcheck.py against uishots serve: 10 of 10 step/width runs pass at 390 and 1280 px (keyboard only, header once, no control under 44 px, no question text, no sideways scroll, Next/Start reachable by Tab). Pictures ~/.cache/uiaudit/setup (not committed). | Verify batch 3 (api-verify-20261217c, 2026-12-16): offline-proven on main: charactersui_test.go TestCharactersUIJS (node stub-DOM walk of the five steps, Back, Esc, plan pick); go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ok. Still needs: setupcheck.py at 390 and 1280 px (keyboard only, 44 px, Tour docked beside content, no overlay over content)."
result: "The 'New hero' sheet is replaced by a Setup page inside Characters (also opens by itself on an empty list and with ?new=1): five steps (game check in plain words, name, class from the rules table, plan cards with name + one-line style + a tested/newer proof line and no ratings, softcore/hardcore stated plainly with a summary and Start), 44 px controls, radio groups, focus on the step heading, Esc and Back. The Tour is now a side help (docked beside the page when wide, after the content on a phone, no focus steal, no dialog over content) and the onboarding panel buttons are 44 px. Asset budget not raised. GAPS (existing endpoints only, nothing invented): (1) no endpoint checks the game folder from the watch app (cmd/d2dsetup has CheckGame but is a separate server), so step 1 judges the heroes list (off, no save folder, no answer, create off); (2) POST /api/characters takes no plan, so the pick is kept in the browser and posted to POST /api/hero/build once the new hero is playing while the Characters page is open; (3) plan cards come from GET /api/hero/build which lists only the playing hero's class, other classes show a plain note and 'My own points'; (4) the proof line is derived from the variant tier (supported = tested), there is no per-plan proof row; (5) hardcore stays off until charsel.HardcoreBuilt; (6) the Tour and Help buttons in watch.html and the welcome text in data/onboarding/en.json are not owned here and still exist. NOT done: no screen-reader pass, fixtures only."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: there was no setup screen (audit findings 7 and 8): New hero was a sheet, and the Tour and Help overlays covered content. Done when: a stranger can name a hero, pick class, plan and mode and start, by keyboard, at 390 and 1280 px, and the help no longer covers the page.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Setup page replaces the New hero sheet: game check, name, class, plan card, mode, Start
- [ ] #2 Tour and Help help is a side help that never covers content; controls at least 44 px
- [ ] #3 Rendered check (tools/uishots/setupcheck.py), node and Go tests pass; asset budget not raised
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
