---
id: TASK-17300
title: 'uifighting: the Fighting tab (plan band, plain summary, Advanced folded, no Survival dial)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T05:50:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
dependencies: []
priority: high
ordinal: 15002100
card: "uifighting"
no_milestone: "build pages redesign line card 6 (docs/research/ui-build-pages-review-2026-12-07.md)"
branch: agent/uifighting
lane: next
wireframe: n/a
verified: U
owns:
  - "internal/watch/web/loadout.js"
  - "internal/watch/web/loadout.css"
  - "internal/watch/web/loadoutpanels.js"
  - "internal/watch/loadoutapi.go"
  - "internal/watch/loadoutpanels.go"
  - "internal/watch/loadoutui.go"
  - "internal/watch/loadoutsummary.go"
  - "internal/watch/loadoutsummary_test.go"
  - "internal/watch/loadoutpanelsjs_test.go"
  - "tools/uishots/fixtures_loadoutpanels.go"
  - "tools/uishots/fightcheck.py"
  - "internal/watch/web/points.js"
  - "internal/watch/web/points.css"
  - "internal/watch/web/buildcards.js"
  - "internal/watch/web/planband.js"
  - "internal/watch/web/nav.json"
  - "internal/watch/pointsui.go"
  - "internal/watch/pointsapi.go"
  - "internal/watch/pointsapi_test.go"
  - "internal/watch/buildcards_test.go"
  - "internal/watch/linkmatrix_test.go"
  - "internal/watch/planwording_test.go"
  - "internal/watch/testdata/buildcards_test.cjs"
  - "internal/watch/testdata/buildcards_dom.txt"
  - "internal/watch/testdata/choosesheet_dom.txt"
  - "internal/watch/testdata/nav_test.cjs"
  - "internal/watch/testdata/planband_test.cjs"
  - "tools/uishots.sh"
  - "tools/uishots/plancheck.py"
  - "tools/uishots/fixtures_builds.go"
  - "tools/uishots/pages.go"
  - "backlog/tasks/task-16501 - planfacts-plan-facts-in-the-catalogue-api-plans-and-the-Setup-fixtures.md"
  - "internal/plandata/build-catalog.json"
  - "internal/plandata/catalog.go"
  - "internal/plandata/catalog_test.go"
  - "internal/plandata/planfacts.go"
  - "internal/plandata/planfacts_test.go"
  - "internal/watch/heroplan.go"
  - "internal/watch/setupapi.go"
  - "internal/watch/setupapi_test.go"
  - "internal/watch/testdata/policysheet/sheet-changed-sorceress.json"
  - "internal/watch/testdata/policysheet/sheet-sorceress.html"
  - "internal/watch/testdata/policysheet/sheet-sorceress.json"
  - "tools/uishots/fixtures_setup.go"
  - "tools/uishots/fixtures_setup_test.go"
  - "tools/uishots/serve.go"
  - "backlog/tasks/task-16500 - planroad-the-plan-as-a-road-status-position-next-point-handoff-gold-and-one-Auto-spend-switch-on-api-hero-build.md"
  - "backlog/tasks/task-16900 - uiplanpage-the-Plan-page-plan-band-road-plan-switcher-one-Auto-spend-switch.md"
  - "internal/points/autoalloc.go"
  - "internal/points/autoalloc_test.go"
  - "internal/points/buildcards.go"
  - "internal/points/buildcards_test.go"
  - "internal/points/desk.go"
  - "internal/points/road.go"
  - "internal/points/road_test.go"
  - "internal/points/sheet.go"
  - "internal/points/store.go"
  - "internal/watch/pointsapi_autospend_test.go"
result: "Fighting page: plan band, summary from GET /api/loadout summary[] (loadoutSummary: casts, support, movement, not learned, where the list comes from; merc and gear are not in the view so they are not said), editor behind Advanced (opens with ?advanced=1 or ?words=1), Survival card removed from the page and its script. The Survival routes and stored choice stay and are readable; no mapping from the stored value to the Policy Boldness dial exists in the backend, so the stored value is inert. Advisor switch is a 44 px switch; locked Apply: new optional price and have on the advisor view show the price against the balance (cmd/d2bot wiring is not in this card, so a real bot shows how it is earned: Apply is earned by saving, it has no price today); tally is not on the page. Tests: fightcheck.py, TestLoadoutSummary, TestLoadoutPanelsJS. Not verified live."
evidence: "go vet and go test -p 1 ./internal/watch ./tools/uishots; python3 -I tools/uishots/fightcheck.py BASE (viewer, 390 and 1280 px, Sorceress and Paladin); node stub-DOM test TestLoadoutPanelsJS"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: build pages redesign review problems 9, 10 and 11 (docs/research/ui-build-pages-review-2026-12-07.md), owner decisions 2026-12-08: one risk dial (Policy Boldness), no ratings, no live questions. Done when: the Loadout tab is Fighting: plan band, a plain summary of how the hero fights, today's editor folded behind Advanced, every control at least 44 px, no Survival presets or sliders, locked Apply says how it is earned or its price against the balance. Stacked on uiplanpage (#2451): its files are listed in owns until it merges.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Plan band on top (web/planband.js loaded, not copied) and a plain summary first; Advanced is collapsed by default and holds the editor
- [x] #2 No control under 44 px (collapsed and open), no Survival dial, presets or sliders, no tally, no developer text, no question text
- [x] #3 A locked Apply shows its price and the stash balance when it is for sale, else how it is earned
- [x] #4 fightcheck.py passes at 390 and 1280 px for Sorceress and Paladin; page at most 1400 px tall at 390 px collapsed; Go and node tests pass
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
