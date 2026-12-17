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
branch: agent/uicharsui2
lane: next
verified: U
owns:
  - "ui/lib/panels/characters.dart"
  - "ui/lib/state/panel_models.dart"
  - "ui/lib/data"
  - "ui/test"
exclusive: []
contracts: []
result: "merged, not verified live: Characters section follows the game's character select; widget tests pass against a fake ActionApi and, since uicharsui2, against ui/tools/replay.py scenario ok (switch, delete, restore, create change the list) and scenario refuse (the bot's 409 words show verbatim) over loopback HTTP; no window run on the lab Mac and no live bot"
evidence: "flutter test (whole ui suite, 561 pass), ui/test/characters_actions_test.dart, ui/test/characters_replay_test.dart; python3 -I ui/tools/wirecheck.py clean"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner report 2026-12-16: cannot select, change or create characters from the UI. Facts: characters.dart is read-only (header comment says create, switch, delete and restore are not offered); the wire exists already (internal/watch/charactersapi.go, docs/charselect.md, 4 POST routes + GET rules), so no api card unless a field is missing. Open: attach-mode bots 404 on /api/characters (card attach404); verify against the fixture first. Check fixtures answer the verbs (ui/test/fixtures, tools/uishots fixtures_actions). ui/test is shared: one worker at a time.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Characters section lets the player switch the played hero, create one (name, class, plan, hardcore from GET /api/characters/rules), delete (archive) and restore, using POST /api/characters, /switch, /delete, /restore on the answer port
- [x] #2 Refusals from the bot show in the bot's own words; the section is tested against the fixture scenario ok and refuse (go run ./tools/uishots serve -scenario ...)
- [x] #3 Read-only note 'not offered here' removed
<!-- AC:END -->
