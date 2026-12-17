---
id: TASK-74347
title: 'flactions: interactive quests, pause, needs actions'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T00:14:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68731000
card: "flactions"
branch: agent/uiactions
lane: next
verified: U
result: "Quests buttons from chunks[].action (start, handin, cancel with confirm, retry, try with risk confirm; choose not drawn: needs item nonce), POST /api/quests/<id>/<verb> {chunk[,confirm]} via the answer listener (ActionApi in ui/lib/live/action_api.dart, HttpLiveApi.send), board re-read after every post, never optimistic; busy, disabled-with-why and bot-reply error lines. Pause/Resume in the Live header (PauseModel, GET/POST /api/pause). Needs buttons disable while a post is in flight. Settings: ONE toggle, check_on_start via POST /api/update/setting (only key that route takes, internal/watch/update.go), behind a confirm; the rest stays read-only. 210 flutter tests pass on the lab Mac (mac.sh check); stubbing the verb in the post fails 3 tests; goldens regenerated, unchanged. Live smoke on an M4 PG bot (act2entry.paladin.from-earned-save, seed 3636), app code (QuestsModel, PauseModel, HttpLiveApi.send) against the real viewer and answer listeners: Stop with confirm replied 'Sisters to the Slaughter stopped.' and the re-read showed in_progress -> ready/start; Pause -> state going_home, Resume -> running. NOT live-verified: Start (no startable offer while the chunk ran; its verb is the same path as Stop) and the Settings toggle (the lab bot has no updater, GET /api/update/settings fails)."
owns:
  - "ui/lib/live/action_api.dart"
  - "ui/lib/state/pause_model.dart"
  - "ui/test/actions_test.dart"
  - "ui/lib/panels/quests.dart"
  - "ui/lib/panels/settings.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/live/live_api.dart"
  - "ui/lib/live/live_view_model.dart"
  - "ui/lib/app.dart"
  - "ui/test/quests_test.dart"
  - "ui/test/settings_test.dart"
  - "ui/test/goldens/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Flutter app was read-only (owner 2026-12-12: get the UI finished). Done when: quest rows carry the bot's own Start/Hand in/Stop/Try again buttons, the Live header has Pause/Resume, and Settings can flip check_on_start, all through existing routes only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Quest buttons post the verbs the bot offers, with busy, disabled and error states, then re-read
- [x] #2 Pause/Resume in the Live header over POST /api/pause
- [x] #3 Settings: check_on_start toggle behind a confirm
- [x] #4 Widget tests fail on a stubbed post; goldens regenerated on the Mac; mac.sh check green
- [ ] #5 Live smoke on an M4 Proving Ground run (verify, not live-checked here)
<!-- AC:END -->
