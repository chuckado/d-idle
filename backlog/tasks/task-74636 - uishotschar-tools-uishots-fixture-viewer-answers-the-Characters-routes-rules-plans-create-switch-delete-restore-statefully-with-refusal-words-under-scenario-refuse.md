---
id: TASK-74636
title: >-
  uishotschar: tools/uishots fixture viewer answers the Characters routes
  (rules, plans, create, switch, delete, restore) statefully, with refusal words
  under -scenario refuse
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T17:02:00Z'
updated_date: '2026-12-16T20:13:00Z'
labels:
  - watch
  - chore
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 68870000
card: "uishotschar"
branch: agent/uishotschar
lane: next
verified: offline
owns:
  - "tools/uishots/fixtures_actions.go"
  - "tools/uishots/fixtures_actions_test.go"
  - "tools/uishots/fixtures_chars.go"
exclusive: []
contracts: []
result: "merged, not verified live (offline fixture only). /api/plans?class= takes the class NAME (setupapi.go PlansHandler -> cat.ForClass); POST /api/characters takes the class id or name (charsel.ClassByID accepts both); the page sends the id"
evidence: "go test -p 1 -count=1 ./tools/uishots (TestActionFixtureCharacters, TestActionFixtureCharactersRefuse) ; re-checked on main 923986dcb (api-verify): go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ./internal/skilltree ./internal/merc ok, D2_TABLES_DIR=/nonexistent go test -short ./internal/watch ok, wirecheck 14 pinned 0 unpinned; ACs read against code, goldens, docs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-ui's TASK-74626 (uicharsui) acceptance box 2 needs fixture scenarios for the Characters section; tools/uishots is api-lane code (docs/ui-test-howto.md section 8 lists the existing verbs). The replay twin ui/tools/replay.py, its test and the howto line are a separate lane-ui card that depends on this one (lane-ui cuts it). No wire change: fixtures only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 under -scenario ok tools/uishots answers statefully GET /api/characters/rules (class table, name rule, hardcore flag), GET /api/plans?class=<name> (plan list with the default plan), and the answer-port POSTs /api/characters (create: name, class, plan, hardcore), /api/characters/switch, /api/characters/delete (archive), /api/characters/restore, backed by the real internal/watch handlers (charactersapi.go) over a small fake desk
- [x] #2 under -scenario refuse the same routes return the bot's real refusal words; a Go test covers both scenarios; the card settles from the Go source whether the class value sent is the class id or the class name and says which for /api/plans
<!-- AC:END -->
