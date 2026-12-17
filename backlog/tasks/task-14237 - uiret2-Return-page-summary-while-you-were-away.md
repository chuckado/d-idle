---
id: TASK-14237
title: 'uiret2: Return page, a plain while-you-were-away summary'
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
card: "uiret2"
wireframe: n/a
no_milestone: "card 4 of the wireframe build order (docs/research/ui-audit-2026-12-07.md, finding 9)"
branch: agent/uiret2
lane: next
verified: U
owns:
  - "internal/watch/returnscreen.go"
  - "internal/watch/returnscreen_test.go"
  - "internal/watch/testdata/returnscreen/"
  - "tools/uishots/pages.go"
  - "tools/uishots/retcheck.py"
exclusive: []
contracts: []
evidence: "go vet + go test -p 1 ./internal/watch ./tools/uishots at nice 19 on the worker host; tools/uishots/retcheck.py against uishots serve: ok at 390 and 1280 px (header, summary sections, no question mark, every control at least 44 px, no sideways scroll). Pictures in ~/.cache/uiaudit/ret (not committed). | Verify batch 3 (api-verify-20261217c, 2026-12-16): offline-proven on main: returnscreen_test.go (TestReturnGoldenTwoBuilds, TestReturnContent); funwire.go now sets ReturnConfig.Waiting (gap in the result is closed on main); go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ok. Still needs: retcheck.py at 390 and 1280 px (header, no question mark, 44 px controls, no sideways scroll)."
result: "Return page: at-a-glance row (time away, monsters killed, deaths, close calls, town trips, quests done, items kept), Waiting for you (link to the choice card at its mounting point, the Quests drawer, and the hand-in tap), Quests done by name, Deaths and what I did, Items kept; What I decided prints the answer, not the question. All controls 44 px. NOT done: funwire.go does not yet set ReturnConfig.Waiting (WaitingFromBoard(questboard.View) is ready; wiring is outside this card's files); hall.go untouched; asset budget unchanged (page CSS/JS are Go strings); no live run."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Return page read as empty chrome and had no place for what waits for the player (audit finding 9). Done when: the page leads with a plain summary and the waiting items, with no question text and 44 px controls, checked at 390 and 1280 px.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Summary row and sections render from events (two builds tested)
- [x] #2 Waiting list with choice link and hand-in tap; no question text
- [ ] #3 retcheck.py passes at 390 and 1280 px
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
