---
id: TASK-74399
title: 'uivideopolicy: game video keeps playing when the window is unfocused'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T21:59:00Z'
updated_date: '2026-12-15T21:26:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68745000
card: "uivideopolicy"
branch: agent/uivideopolicy
lane: next
verified: U
evidence: "merged via queue #3206 (commit 933ea19, 2026-12-13); not verified live"
result: "Video keeps playing unfocused (inactive); hidden/paused/detached or panel off screen stops; idle gate off by default (idleAfter null), fps cap unchanged. mac.sh check green (345 tests). Not verified in a live window."
owns:
  - "ui/lib/state/video_model.dart"
  - "ui/lib/panels/video_panel.dart"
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
- [x] #1 Video plays while unfocused (inactive), stops when hidden/paused/detached or panel off screen
- [x] #2 Idle gate off by default; fps cap unchanged
- [x] #3 Unit tests and mac.sh check pass
<!-- AC:END -->
