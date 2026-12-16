---
id: TASK-74636
title: 'uishotschar: tools/uishots fixture viewer answers the Characters routes (rules, plans, create, switch, delete, restore) statefully, with refusal words under -scenario refuse'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T17:02:00Z'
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
verified: U
owns:
  - "tools/uishots/fixtures_actions.go"
  - "tools/uishots/fixtures_actions_test.go"
  - "tools/uishots/fixtures_chars.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-ui's TASK-74626 (uicharsui) acceptance box 2 needs fixture scenarios for the Characters section; tools/uishots is api-lane code (docs/ui-test-howto.md section 8 lists the existing verbs). The replay twin ui/tools/replay.py, its test and the howto line are a separate lane-ui card that depends on this one (lane-ui cuts it). No wire change: fixtures only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 under -scenario ok tools/uishots answers statefully GET /api/characters/rules (class table, name rule, hardcore flag), GET /api/plans?class=<name> (plan list with the default plan), and the answer-port POSTs /api/characters (create: name, class, plan, hardcore), /api/characters/switch, /api/characters/delete (archive), /api/characters/restore, backed by the real internal/watch handlers (charactersapi.go) over a small fake desk
- [ ] #2 under -scenario refuse the same routes return the bot's real refusal words; a Go test covers both scenarios; the card settles from the Go source whether the class value sent is the class id or the class name and says which for /api/plans
<!-- AC:END -->
