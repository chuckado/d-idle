---
id: TASK-17600
title: 'policycompact: compact plan band on the Policy page, the word tally replaced by points'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T06:40:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
  - lane-api
dependencies: []
priority: high
ordinal: 15003100
card: "policycompact"
no_milestone: "follow-up to uipolicyplan (Fable review problem 11: tally never explained)"
branch: agent/policycompact
lane: next
wireframe: n/a
verified: U
owns:
  - "internal/watch/policysheet.go"
  - "internal/watch/policyplancard_test.go"
  - "internal/watch/web/planband.js"
  - "internal/watch/web/points.css"
  - "internal/watch/web/panels/zone-map/panel.js"
  - "internal/watch/web/panels/tally/panel.js"
  - "internal/watch/currency.go"
  - "internal/watch/pactui.go"
  - "internal/watch/testdata/currency-sorceress.json"
  - "internal/watch/testdata/currency-paladin.json"
  - "internal/watch/testdata/zonemap/zonemap_dom.js"
  - "internal/watch/testdata/zonemap/zonemap_dom.txt"
  - "internal/watch/policyvisible.json"
  - "internal/watch/testdata/policysheet/sheet-sorceress.html"
  - "internal/watch/testdata/policysheet/sheet-sorceress.json"
  - "internal/watch/testdata/policysheet/sheet-paladin.json"
  - "internal/watch/testdata/policysheet/sheet-changed-sorceress.json"
  - "internal/watch/testdata/policysheet/sheet-changed-paladin.json"
  - "tools/uishots/policycheck.py"
  - "tools/uishots/policy_page_test.go"
  - "tools/uishots/plancheck.py"
evidence: "go vet and go test -p 1 ./internal/watch ./tools/uishots (worker host, nice 19); tools/uishots/pagechecks.sh (policycheck 390/1280, Sorceress and Paladin) | Verify batch 3 (api-verify-20261217c, 2026-12-16): offline-proven on main: tools/uishots/policy_page_test.go and policyplancard_test.go word denylists include tally; policycheck.py MAX_H = 1400 and DENY include tally; remaining tally hits on main are code comments, internal ids and the frozen Tally panel title; go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ok. Still needs: pagechecks.sh / policycheck.py at 390 and 1280 px (page height under 1,400, plan band compact) for Sorceress and Paladin."
result: "Policy page plan band is compact (planband.js option compact: state chip and level meter in one row, no name, next point or reason; Open plan link stays); the Open plan link shares its row, the plan card pointer and card padding are tighter; the Boldness line is shorter; policycheck.py bound back to 1,400 px (page 1,353 px at 390 px, the 1,300 aim not reached). Player-facing 'tally' is now 'points' (Policy locked options and error, zone-map charter, tally panel next line, currency text, pact line); internal ids, the panel title Tally (frozen compat contract) and the Return screen section title are unchanged. 'tally' added to the jargon lists of policycheck.py, policy_page_test.go and plancheck.py. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: uipolicyplan grew the Policy page to 1,547 px at 390 px; tally was never explained. Done when: compact band, bound 1,400, no tally word.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The Policy plan band is compact and policycheck.py passes with MAX_H 1,400 (1,353 measured) at 390 px
- [x] #2 The player-facing word tally is replaced by points and cannot return (denylists)
- [ ] #3 Go tests and goldens updated; policycheck passes at 390 and 1280 px for Sorceress and Paladin
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
