---
id: TASK-17200
title: 'uitreeplan: the Tree tab knows the plan (plan band, marks on the road, next point, one tree at a time)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T06:00:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
dependencies: []
priority: high
ordinal: 15003000
card: "uitreeplan"
no_milestone: "build pages redesign line card 5 (docs/research/ui-build-pages-review-2026-12-07.md)"
branch: agent/uitreeplan
lane: next
wireframe: n/a
verified: U
owns:
  - "backlog/tasks/task-16500 - planroad-the-plan-as-a-road-status-position-next-point-handoff-gold-and-one-Auto-spend-switch-on-api-hero-build.md"
  - "backlog/tasks/task-16900 - uiplanpage-the-Plan-page-plan-band-road-plan-switcher-one-Auto-spend-switch.md"
  - "internal/watch/web/skills.js"
  - "internal/watch/web/skills.css"
  - "internal/watch/skillsapi.go"
  - "internal/watch/skillsui.go"
  - "internal/watch/skillsplan_test.go"
  - "tools/uishots/fixtures_skills.go"
  - "tools/uishots/treecheck.py"
  - "docs/skilltrees.md"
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
  - "internal/points/autoalloc.go"
  - "internal/points/autoalloc_test.go"
  - "internal/points/buildcards.go"
  - "internal/points/buildcards_test.go"
  - "internal/points/desk.go"
  - "internal/points/plan.go"
  - "internal/points/road.go"
  - "internal/points/road_test.go"
  - "internal/points/sheet.go"
  - "internal/points/store.go"
  - "internal/watch/pointsapi_autospend_test.go"
evidence: "go vet and go test -p 1 ./internal/watch ./tools/uishots (on the worker host through labrun, nice 19); python3 -I tools/uishots/treecheck.py BASE (sorceress and paladin viewers, 390 and 1280 px); node stub-DOM test TestSkillsJSPlanMarks"
result: "Tree tab (/watch/skills, sub-tab Tree): the plan band on top (planband.js loaded, one /api/hero/build request shared with the road); skills on the plan's road carry Next / Done / Later in words, the next point is thick, now-of-goal on the tile, off-plan skills quiet, On my plan / All chips; one plain line on who spends (the bot, or by hand only when Auto-spend is off and the allocate flag is on); the three trees are tabs below 56 rem (one at a time, the plan's main tree first), three columns from 56 rem; controls 44 px or more; the confirm question sheet and developer text removed; shared header. Tests: node stub-DOM TestSkillsJSPlanMarks, TestSkillsPageLoadsPlanBand, tools/uishots/treecheck.py at 390 and 1280 px for Sorceress and Paladin (no plan, on plan, Auto-spend off). Not verified live: no live hero; tree names stay Tree N (no class-page to tab-name table); plan skills are matched by name; no asset-budget entry (the Skills page is not budgeted). Stacked on uiplanpage (#2451)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: build pages redesign review problems 8 and 11 (docs/research/ui-build-pages-review-2026-12-07.md), owner decisions 2026-12-08 (plan is the default, no ratings, ADR 0034). Done when: the Tree tab shows the plan band, marks the plan's skills (done, next, later) with the next point highlighted, says who spends the points, shows one tree at a time on a phone with the plan's main tree first, and has no question text, developer text or control under 44 px. Stacked on uiplanpage (#2451) and its parents: their files are listed in owns until they merge (ownscheck diffs against origin/main).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The plan band opens the Tree tab (planband.js loaded, not copied) and the road is read from the same request
- [x] #2 Skills on the plan carry Next, Done or Later in words; the next point is highlighted; off-plan skills are quiet; On my plan and All chips
- [x] #3 One plain line on who spends the points; the press-to-spend mode only when Auto-spend is off
- [x] #4 One tree visible at a time at 390 px with the plan's main tree first; three columns at 1280 px
- [x] #5 treecheck.py passes at 390 and 1280 px for Sorceress and Paladin; Go and node tests pass
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
