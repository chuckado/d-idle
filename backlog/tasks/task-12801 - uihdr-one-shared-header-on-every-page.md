---
id: TASK-12801
title: 'uihdr: one shared header on every page (title, hero, plan chip, status, nav, 44 px)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T22:00:00Z'
updated_date: '2026-12-07T22:00:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 736000
card: "uihdr"
wireframe: n/a
no_milestone: "card 1 of the wireframe build order (docs/research/ui-audit-2026-12-07.md, finding 14)"
branch: agent/uihdr
lane: next
verified: U
owns:
  - "internal/watch/web/nav.js"
  - "internal/watch/web/nav.css"
  - "internal/watch/web/nav.json"
  - "internal/watch/web/shell.css"
  - "internal/watch/web/tokens.css"
  - "internal/watch/header_test.go"
  - "internal/watch/testdata/nav_test.cjs"
  - "tools/uishots/hdrcheck.py"
exclusive: []
contracts: []
evidence: "go vet + go test -p 1 ./internal/watch ./tools/uishots on the worker host at nice 19: ok. tools/uishots/hdrcheck.py against uishots serve: 20 of 20 page/width runs pass (one header, one h1, hero/plan/state filled, header controls at least 44 px, no sideways scroll, skip link first). Pictures ~/.cache/uiaudit/hdr/shots-before and shots-after (not committed). | Verify batch 3 (api-verify-20261217c, 2026-12-16): offline-proven on main: header_test.go (TestHeaderTitlesCoverEveryPage, TestNavStylesTouchTargets: min-block-size 44px in nav.css), nav_test.cjs via linkmatrix_test.go; createHeader and skip link in web/nav.js; go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ok. Still needs: hdrcheck.py (npx/playwright, uishots serve) at 390 and 1280 px: rendered 44 px, skip-link-first Tab order, no sideways scroll."
result: "web/nav.js createHeader builds one header on every page: app mark, page title (h1 on the five band pages, a plain title on the pages that own an h1), hero name and class and level, plan chip (name and one line of play style), status dot with plain words, nav in the header on a wide window and the bottom bar on a phone, skip link, aria labels. Nav items and Skills sub-tabs are 44 px. Fixed frames (cockpit, Gear canvas, Characters) subtract --d-hdr-h. Skills, Points and Loadout lose their old status band. Asset budget unchanged (not raised). NOT done: /api/hero has no plan field yet (the chip stays hidden until the backend sends plan {name, style}; tested with a stubbed reply); Live, Policy, Setup, Return, Journey, Vault bodies untouched; no screen-reader pass."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: four pages used three different headers (audit finding 14) and small touch targets (finding 16). Done when: every page shows the one header, header controls are at least 44 px, and the rendered check passes at 390 and 1280 px.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One header on every page with title, hero, plan chip, status in plain words and nav
- [ ] #2 Header and nav controls at least 44 px; keyboard order starts with a skip link; aria labels
- [ ] #3 Rendered check (tools/uishots/hdrcheck.py) and node/Go tests pass; asset budget not raised
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
