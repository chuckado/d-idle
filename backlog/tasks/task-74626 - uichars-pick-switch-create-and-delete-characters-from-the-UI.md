---
id: TASK-74626
title: 'uicharsui: pick, switch, create and delete characters from the UI'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T16:48:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: high
ordinal: 68872000
card: "uicharsui"
branch: agent/uicharsui
lane: next
verified: U
owns:
  - "ui/lib/panels/characters.dart"
  - "ui/lib/state/panel_models.dart"
  - "ui/lib/data"
  - "ui/test"
exclusive: []
contracts: []
result: "merged, not verified live: Characters section follows the game's character select (Level N Class, Hardcore, Create New Character, Delete Character); widget tests against a fake ActionApi pass; fixture viewer has no characters verbs so the scenario ok/refuse check is open; partial: box 2 waits for TASK-74636 (uishotschar) and TASK-74638 (uireplaychar)"
evidence: "flutter test (whole ui suite), ui/test/characters_actions_test.dart"
partial: true
partial_reason: "box 2 (fixture scenarios ok and refuse) needs TASK-74636 uishotschar and TASK-74638 uireplaychar to land first"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner report 2026-12-16: cannot select, change or create characters from the UI. Facts: characters.dart is read-only (header comment says create, switch, delete and restore are not offered); the wire exists already (internal/watch/charactersapi.go, docs/charselect.md, 4 POST routes + GET rules), so no api card unless a field is missing. Open: attach-mode bots 404 on /api/characters (card attach404); verify against the fixture first. Check fixtures answer the verbs (ui/test/fixtures, tools/uishots fixtures_actions). ui/test is shared: one worker at a time.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Characters section lets the player switch the played hero, create one (name, class, plan, hardcore from GET /api/characters/rules), delete (archive) and restore, using POST /api/characters, /switch, /delete, /restore on the answer port
- [ ] #2 Refusals from the bot show in the bot's own words; the section is tested against the fixture scenario ok and refuse (go run ./tools/uishots serve -scenario ...)
- [x] #3 Read-only note 'not offered here' removed
<!-- AC:END -->
