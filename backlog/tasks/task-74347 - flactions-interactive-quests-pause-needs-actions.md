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
milestone: m-19
dependencies: []
priority: medium
ordinal: 68731000
card: "flactions"
branch: agent/uiactions
lane: next
verified: U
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
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Quest buttons post the verbs the bot offers, with busy, disabled and error states, then re-read
- [ ] #2 Pause/Resume in the Live header over POST /api/pause
- [ ] #3 Settings: check_on_start toggle behind a confirm
- [ ] #4 Widget tests fail on a stubbed post; goldens regenerated on the Mac; mac.sh check green
- [ ] #5 Live smoke on an M4 Proving Ground run (verify, not live-checked here)
<!-- AC:END -->
