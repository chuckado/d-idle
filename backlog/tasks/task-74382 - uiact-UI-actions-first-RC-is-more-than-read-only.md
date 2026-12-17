---
id: TASK-74382
title: 'uiact: UI actions, first RC is more than read-only'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T18:58:00Z'
updated_date: '2026-12-15T21:25:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: medium
ordinal: 68740000
card: "uiact"
no_milestone: "ui RC track"
branch: agent/uiact
lane: next
verified: U
evidence: "merged via queue #3182 (commit 2ca79be, 2026-12-13); not verified live"
owns:
  - "ui/lib/panels/orders.dart"
  - "ui/lib/panels/quests.dart"
  - "ui/lib/panels/settings.dart"
  - "ui/lib/panels/quest_strip.dart"
  - "ui/lib/live/action_api.dart"
  - "ui/lib/live/live_api.dart"
  - "ui/lib/state/pause_model.dart"
  - "ui/lib/state/panel_models.dart"
  - "ui/test/orders_actions_test.dart"
  - "ui/test/quests_board_test.dart"
  - "ui/test/settings_test.dart"
  - "ui/test/actions_test.dart"
  - "ui/test/answer_base_test.dart"
exclusive: []
result: "Orders place/charter/cancel, quest mode/auto-start/away-dismiss, automation switches; 267 widget tests green on the lab Mac (flutter test); NOT verified against a real bot."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the first RC must let the player act from the app, not only read. Done when: Orders, quest board and Settings drive the existing answer-listener routes through ActionApi with the server's words shown.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Orders: place, charter yes, cancel with confirm
- [x] #2 Quests: mode, auto-start, away dismiss
- [x] #3 Settings: automation switches
- [x] #4 Widget tests with a fake ActionApi pass on the lab Mac
<!-- AC:END -->
