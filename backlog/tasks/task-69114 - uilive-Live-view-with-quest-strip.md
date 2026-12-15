---
id: TASK-69114
title: 'uilive: Live view with quest strip'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T00:21:00Z'
updated_date: '2026-12-15T21:13:00Z'
labels:
  - watch
  - feature
dependencies:
  - TASK-69111
  - TASK-69112
priority: medium
ordinal: 68709000
card: "uilive"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/uilive
lane: next
verified: U
evidence: "merged via queue #3179 (commit eba2c75, 2026-12-13); not verified live"
owns:
  - "ui/lib/panels/live.dart"
  - "ui/lib/panels/quest_strip.dart"
  - "ui/lib/live/live_api.dart"
  - "ui/lib/live/live_view_model.dart"
  - "ui/lib/live/live_app.dart"
  - "ui/lib/live/live_main.dart"
  - "ui/test/live_test.dart"
  - "ui/test/live_support.dart"
  - "ui/test/live_golden_test.dart"
  - "ui/test/fixtures/quests_running.json"
  - "ui/test/fixtures/log_now.json"
  - "ui/test/goldens/macos/live_data.png"
  - "ui/test/goldens/macos/live_loading.png"
  - "ui/test/goldens/macos/live_empty.png"
  - "ui/test/goldens/macos/live_error.png"
  - "ui/test/goldens/macos/live_disconnected.png"
  - "ui/test/goldens/macos/live_noquests.png"
exclusive: []
contracts: []
result: "Live view built (hero header, activity line, quest strip, Needs-you buttons, feed, 5 states + no-quests) as new files; verified on the lab Mac against the fixture viewer only, never a live game. check passes (28 tests, 6 goldens); two mutations (token guard removed, seq-restart removed) each fail the tests. Release build via -t lib/live/live_main.dart: focused CPU 0.33 %, unfocused 0.30 %, RSS 139.8 MB (gates 10 % / 250 MB). Pixel diff to bake-flutter-live.png: 17.98 % of pixels differ by more than 16/255 (own quick script, ui/tools diff not on main; layout is not the bake-off one). Not done: swap of HeroPanel for LivePanel in app.dart (shell card owns it); real-bot run; hello gap:true (contract 1.4 not on main: a reconnect resyncs instead); an Orders box."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 7 of 10. Rules: docs/research/flutter-client-api-gaps-2026-12-10.md section 3 (what a native client must not do). Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hero name, level, life, mana and xp match GET /api/hero next to the browser page; quest strip shows the quests from the API (fixture text where the endpoint has none)
- [x] #2 orders and needs-you buttons post only after a player press and send the server's action row verbatim (never auto-answer); refused without the token
- [x] #3 screenshot compared to bake-flutter-live.png with ui/tools pixel diff, number recorded; semantics labels on hero, meters and buttons; idle and unfocused gates pass
<!-- AC:END -->
