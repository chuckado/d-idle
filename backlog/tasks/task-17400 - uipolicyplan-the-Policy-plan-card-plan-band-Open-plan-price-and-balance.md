---
id: TASK-17400
title: 'uipolicyplan: the Policy plan card (plan band, Open plan, locked options with price and balance)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T06:10:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
dependencies: []
priority: high
ordinal: 15003000
card: "uipolicyplan"
no_milestone: "build pages redesign line card 7 (docs/research/ui-build-pages-review-2026-12-07.md)"
branch: agent/uipolicyplan
lane: next
wireframe: n/a
verified: U
owns:
  - "internal/watch/policysheet.go"
  - "internal/watch/policysheet_test.go"
  - "internal/watch/policyplancard_test.go"
  - "internal/watch/policyvisible.json"
  - "internal/watch/testdata/policysheet/sheet-changed-paladin.json"
  - "internal/watch/testdata/policysheet/sheet-changed-sorceress.json"
  - "internal/watch/testdata/policysheet/sheet-paladin.json"
  - "internal/watch/testdata/policysheet/sheet-sorceress.html"
  - "internal/watch/testdata/policysheet/sheet-sorceress.json"
  - "cmd/d2bot/repairwire.go"
  - "tools/uishots/policycheck.py"
  - "tools/uishots/pages.go"
  - "backlog/tasks/task-16900 - uiplanpage-the-Plan-page-plan-band-road-plan-switcher-one-Auto-spend-switch.md"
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
  - "tools/uishots/fixtures_setup.go"
  - "tools/uishots/fixtures_setup_test.go"
  - "tools/uishots/serve.go"
evidence: "go vet and go test -p 1 ./internal/watch ./tools/uishots ./cmd/d2bot (worker host, nice 19); python3 -I tools/uishots/policycheck.py BASE (sorceress and paladin viewers, 390 and 1280 px); TestPolicyPlanCardWords"
result: "Policy plan card = the plan name and style, the plan band (web/planband.js, loaded not copied, mounted from /api/hero/build), an Open plan link and a pointer to the Plan tab for changing the plan (the change stays on the Plan page). Locked options show the price AND the tally balance (/api/policy tally.have from the tally strip; 'You have 42, 78 short.'), the buy tap is off while short. Boldness stays the one risk dial with a plain line of what it changes. No questions, no developer text, taps 44 px. policycheck.py extended (band, Open plan, price and balance) and passes at 390 and 1280 px for Sorceress and Paladin; goldens updated. Not verified live (no live hero). Stacked on uiplanpage."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: build pages redesign review problems 10 and 11 and page 5 (docs/research/ui-build-pages-review-2026-12-07.md), owner decisions 2026-12-08. Done when: the Policy plan card is the plan band plus Open plan, locked options show price and balance, Boldness has a plain line. Stacked on uiplanpage (#2451): its files are listed in owns until it merges.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The plan card shows the plan band (planband.js) and an Open plan link to the Plan tab, with a pointer for changing the plan
- [x] #2 Locked options show price and the gold (tally) balance; the buy tap is off while the balance is short
- [x] #3 Boldness keeps its place with a plain line of what it changes; no questions, no developer text, taps 44 px
- [x] #4 policycheck.py passes at 390 and 1280 px for Sorceress and Paladin (band, Open plan, price and balance checked); goldens and Go tests updated
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
