---
id: TASK-74379
title: 'livegame: live gameplay view (stall, overlay, fullscreen, responsive Live)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T18:53:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68740000
card: "livegame"
branch: agent/uilive
lane: next
verified: U
result: "Live view: stall/reconnect, overlay, fit, fullscreen (needs a Navigator above Shell), responsive Live, native-rate cap 30 (nativeFps 25). Offline tests only (flutter test, fake frames + loopback bench 30 fps end to end); not verified against a live bot."
owns:
  - "ui/lib/panels/video_panel.dart"
  - "ui/lib/state/video_model.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/live_view/"
  - "ui/test/video_panel_test.dart"
  - "ui/test/live_view_test.dart"
  - "ui/test/live_fps_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Video model detects a stalled stream and reconnects with clear states
- [x] #2 Video panel has hero/area/activity overlay, fit toggle and fullscreen
- [x] #3 Live section composes video, feed, hero and quest strip at desktop and narrow widths
- [x] #4 Widget tests with fake frames pass
- [ ] #5 Live check: run against a real bot with -watch-video (not run)
<!-- AC:END -->
