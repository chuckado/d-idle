---
id: TASK-14900
title: 'hallfit: Hall of Fame readable at 390 px and 1280 px'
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
ordinal: 738000
wireframe: n/a
no_milestone: "UI audit follow-up (docs/research/ui-audit-2026-12-07.md, Hall table cut off at 390 px)"
card: "hallfit"
branch: agent/hallfit14900
lane: next
verified: U
owns:
  - "internal/watch/hall.go"
  - "internal/watch/hall_test.go"
  - "internal/watch/testdata/hall.html"
  - "tools/uishots/hallcheck.py"
  - "tools/uishots/fixtures_nav.go"
evidence: "tools/uishots/hallcheck.py against uishots serve: ok at 390 and 1280 px (header, no sideways scroll, controls >= 44 px, no '?', six labels per card, no clipped text); hdrcheck.py hall ok"
result: "Hall page is cards (not a table) in plain words (Time in game, Real time, Best find, How it ended); checked headless at 390 and 1280 px, pictures in ~/.cache/uiaudit/hall. Hall CSS stays an inline Go string (hallCSS), not counted by the asset budget; no ceiling raised. Not verified on a real phone."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the UI audit (docs/research/ui-audit-2026-12-07.md) found the Hall table cut off at 390 px. Done when: the Hall is readable at 390 and 1280 px with the shared header, no sideways scroll, plain column words.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cards instead of a table, plain words, shared header, controls >= 44 px
- [x] #2 tools/uishots/hallcheck.py and a Go page-text test
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
