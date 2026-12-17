---
id: TASK-13800
title: 'uilive2: Live page without questions, with a Now line, counter row and Why feed, 44 px controls'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T22:40:00Z'
updated_date: '2026-12-07T22:40:00Z'
labels:
  - watch
  - feature
  - unverified-live
  - lane-api
dependencies: []
priority: medium
ordinal: 737000
card: "uilive2"
wireframe: n/a
no_milestone: "card 2 of the wireframe build order (docs/research/ui-audit-2026-12-07.md, findings 1, 2, 3, 4, 16, 18 partly)"
branch: agent/uilive2
lane: next
verified: U
owns:
  - "internal/watch/assetbudget_test.go"
  - "internal/watch/glance_test.go"
  - "internal/watch/layout_test.go"
  - "internal/watch/testdata/counters_panel.js"
  - "internal/watch/testdata/glance_dom.js"
  - "internal/watch/testdata/glance_dom_needs-count_error.txt"
  - "internal/watch/testdata/glance_dom_needs-count_one.txt"
  - "internal/watch/testdata/glance_dom_needs-count_three.txt"
  - "internal/watch/testdata/glance_dom_needs-count_zero.txt"
  - "internal/watch/testdata/glance_dom_statusline_danger.txt"
  - "internal/watch/testdata/glance_dom_statusline_longreason.txt"
  - "internal/watch/testdata/glance_dom_statusline_ok.txt"
  - "internal/watch/testdata/glance_dom_statusline_warn.txt"
  - "internal/watch/testdata/glancepanels/dom.js"
  - "internal/watch/testdata/glancepanels/needs-you_empty.txt"
  - "internal/watch/testdata/glancepanels/needs-you_five-rows.txt"
  - "internal/watch/testdata/glancepanels/needs-you_one-red.txt"
  - "internal/watch/testdata/glancepanels/needs-you_red-amber.txt"
  - "internal/watch/testdata/layout_cockpit.js"
  - "internal/watch/web/components.css"
  - "internal/watch/web/layout.json"
  - "internal/watch/web/layouts/cockpit.json"
  - "internal/watch/web/onboarding.json"
  - "internal/watch/web/panels/counters/panel.css"
  - "internal/watch/web/panels/counters/panel.js"
  - "internal/watch/web/panels/counters/panel.json"
  - "internal/watch/web/panels/needs-count/panel.css"
  - "internal/watch/web/panels/needs-count/panel.js"
  - "internal/watch/web/panels/needs-count/panel.json"
  - "internal/watch/web/panels/needs-you/panel.css"
  - "internal/watch/web/panels/needs-you/panel.js"
  - "internal/watch/web/panels/needs-you/panel.json"
  - "internal/watch/web/panels/orders/panel.css"
  - "internal/watch/web/panels/statusline/panel.css"
  - "internal/watch/web/panels/statusline/panel.js"
  - "tools/uishots/livecheck.py"
exclusive: []
contracts: []
evidence: "go vet + go test -p 1 ./internal/watch ./tools/uishots on the worker host at nice 19: ok. tools/uishots/livecheck.py against uishots serve: ok at 390 and 1280 px (no question text, Now line, four counters, Why feed, no control under 44 px except the zone map node rows). Pictures in the local audit cache, before and after (not committed). | Verify batch 3 (api-verify-20261217c, 2026-12-16): offline-proven on main: TestGlanceGoldens, TestGlancePanelDOMGoldens, TestCountersPanelRules, TestGlancePanelsFollowTheContract, assetbudget_test.go (watch.html budget since raised again to 184000 by uijourney); go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ok. Still needs: livecheck.py at 390 and 1280 px: counter row, Now line, Why feed in both modes, 44 px controls (zone map nodes excepted)."
result: "Live shows statements only (ADR 0034): needs-you is 'What the hero sees' with no buttons, questions, proposals and quest offers left out, a broken weapon reads 'the hero repairs it itself on the next town visit'; the count pill is a link to Return ('N notes'); the statusline popover drops the Risk row; the tour text no longer says questions take a while. New panels/counters holds the Now line, the counter row (session time, town trips, close calls, deaths) and the Why feed, first in the Orders tab on a phone and at the top of the rail on a wide window. Orders buttons, the log rows, d-btn sm and the phone tab bar are 44 px. Asset budget raised 180000 to 182000 (new panel, reason in assetbudget_test.go). NOT done / U: the Why feed is the first item of the default Orders tab, under the picture, not above the picture (needs a new phone slot in layout.js/shell, not in this card's files); close calls are expeditions with a recorded close call (no bot counter); the backend still sends the repair and proposal needs (the page hides them, the backend should stop); zone map node rows (22 px) and the Tour and Help buttons keep their size only where another card owns them; repair feed line 'Repaired your weapon' needs a backend event; no screen-reader pass."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Live page still showed live questions, no counter row and no Now line, and 12 to 21 controls were under 44 px (audit findings 1 to 4 and 16). Done when: no question text, the counter row and Now line show at 390 and 1280 px, and the rendered check passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 No question or verdict text on Live; statements only
- [ ] #2 Counter row, Now line and Why feed present in both modes
- [ ] #3 Controls at least 44 px (zone map nodes excepted, named in result); rendered check, node and Go tests pass
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
