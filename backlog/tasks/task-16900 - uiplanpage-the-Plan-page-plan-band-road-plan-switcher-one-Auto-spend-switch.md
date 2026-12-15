---
id: TASK-16900
title: 'uiplanpage: the Plan page (plan band, road, plan switcher, one Auto-spend switch)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T05:40:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
dependencies: []
priority: high
ordinal: 15002000
card: "uiplanpage"
no_milestone: "build pages redesign line card 4 (docs/research/ui-build-pages-review-2026-12-07.md)"
branch: agent/uiplanpage
lane: next
wireframe: n/a
verified: U
owns:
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
evidence: "go vet and go test -p 1 ./internal/watch ./tools/uishots; python3 -I tools/uishots/plancheck.py BASE (sorceress and paladin viewers, 390 and 1280 px); node stub-DOM tests TestBuildCardsDOM, TestPlanBandDOM, TestNavJS"
result: "Skills area is Plan (default, /watch/points), Tree, Fighting (nav.json; old ?tab=build opens Plan). web/planband.js (plan name, five states as glyph and word, level meter, next point; interface in its header, reused by cards 5 to 7). Plan page: band, held points / Waiting on you (only while Auto-spend is off), ONE Auto-spend switch, the road (done folded, you are here, next steps, held, You will see milestones, end of table), attributes as one row with plus buttons only when spending by hand, plan switcher from /api/plans (community orders folded, never preselected, respec price with the gold balance), Choose via the plan confirm sheet. Stars, pros and cons, developer text and the Build cards are gone. Tests: node stub-DOM TestBuildCardsDOM and TestPlanBandDOM, tools/uishots/plancheck.py at 390 and 1280 px for Sorceress and Paladin fixtures (no plan, on plan, Auto-spend off), fixture viewer is class-aware. Not verified live: no live hero; the respec button stays closed (no respec verb), the road lists the rows the wire sends (cut at level 30). Stacked on planroad and planfacts."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: build pages redesign review problems 1, 2, 4 to 7 and 11 (docs/research/ui-build-pages-review-2026-12-07.md), owner decisions 2026-12-08. Done when: the Skills area has Plan (default), Tree and Fighting; the Plan tab shows the plan band, the road, one Auto-spend switch, the attributes, the plan switcher with community orders folded; no stars, pros, cons or developer text. Stacked on planroad (#2445) and planfacts (#2446): their files are listed in owns until they merge (ownscheck diffs against origin/main).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Plan tab is the default Skills sub-tab (Plan, Tree, Fighting); old /watch/points?tab=build still opens it
- [x] #2 planband.js (documented interface) draws plan name, one of five states, level meter and next point; reused by cards 5 to 7
- [x] #3 The road shows done (folded), you are here, the next steps, held points as held, milestones from the plan facts and the end of the table
- [x] #4 ONE Auto-spend switch, gold and respec price with the balance, no stars/pros/cons, no developer text, no question text
- [x] #5 plancheck.py passes at 390 and 1280 px for Sorceress and Paladin fixtures; Go and node tests pass
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
