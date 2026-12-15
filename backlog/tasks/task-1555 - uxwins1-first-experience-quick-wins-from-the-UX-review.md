---
id: TASK-1555
title: 'uxwins1: first-experience quick wins from the UX review'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T05:52:00Z'
updated_date: '2026-12-03T06:40:00Z'
labels:
  - watch
  - feature
  - unverified-live
dependencies: []
priority: medium
ordinal: 712000
card: "uxwins1"
no_milestone: "follow-up quick wins of the uxreview card"
branch: agent/uxwins1
lane: next
verify: live
owns:
  - "README.md"
  - "cmd/didlebundle/"
  - "cmd/d2bot/vaultkeep.go"
  - "docs/reset.md"
  - "docs/standalone-bundle.md"
  - "docs/standalone-quickstart.md"
  - "internal/questboard/desk.go"
  - "internal/watch/funwire.go"
  - "internal/watch/herostrip_test.go"
  - "internal/watch/resetui_test.go"
  - "internal/watch/returnscreen.go"
  - "internal/watch/returnscreen_test.go"
  - "internal/watch/vaultapi.go"
  - "internal/watch/vaultapi_test.go"
  - "internal/watch/testdata/quests/"
  - "internal/watch/testdata/questui/"
  - "internal/watch/testdata/returnscreen/"
  - "internal/watch/web/panels/hero-meters/"
  - "internal/watch/web/panels/quest-board/"
  - "internal/watch/web/panels/quest-list/"
  - "internal/watch/web/resetui.js"
  - "internal/watch/web/shell.css"
  - "internal/watch/web/shell.js"
  - "internal/watch/web/utilities.css"
exclusive: []
contracts: []
result: "Seven review quick wins, one commit each: (a) failed double-click start holds the console (holdConsole, exit code unchanged); (b) wizard preamble, class names (ParseClass accepts names and numbers), plain game-folder headline; (c) README SmartScreen box; (d) Reset out of the header into the menu as Restart the bot with a confirm, Help visible in the band; (e) return screen and vault refusals in player wording (quest titles, no developer sections, switched-off sections hidden); (f) hero strip row (name, class, level, difficulty, area, gold, deaths this session); act number is NOT shown, it is not in /api/hero; (g) Andariel readiness line on the quest row from the board word and act gate reasons. NOT verified live: loopback pages from the simulated runner in headless Chrome only (no horizontal scroll at 390 px, strip and Help seen), no Windows run, no real bot. Not build-specific (class names come from classes.json and plandata). Tests: go vet and go test -short for ./... on the worker host; node harnesses in internal/watch (resetui, hero strip, quest ui); goldens regenerated for quests and the return screen."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the 2026-12-03 UX review (docs/reviews/ux-review-2026-12-03.md) found the first run and the live screen losing a stranger before Andariel; these are its quick wins that need no user decision (I2, I3, I4, I5, I6, D1, D2 part, D5, R2, R3, V2 part). Done when: the seven boxes are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Failed Windows double-click start holds the console (Press Enter to close) without changing the exit code
- [x] #2 Wizard preamble and class names instead of d2d class index; plain game-folder verdict
- [x] #3 README unsigned-download (SmartScreen) box
- [x] #4 Reset moved into the More menu as Restart the bot with a confirm; Help visible in the band
- [x] #5 Return screen and vault refusals in player wording
- [x] #6 Hero strip under the cockpit band
- [x] #7 Andariel readiness line on the quest row
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
