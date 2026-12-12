---
id: TASK-74341
title: 'flvideo: Video panel in the Live view'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T22:08:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 68730000
card: "flvideo"
no_milestone: "owner decided Flutter 2026-12-10; native UI week one"
branch: agent/uivideo
lane: next
verified: U
owns:
  - "ui/lib/panels/video_panel.dart"
  - "ui/lib/state/video_model.dart"
  - "ui/test/video_panel_test.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/app.dart"
  - "ui/test/goldens/macos"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Video panel starts only visible and focused, stops hidden, unfocused or idle
- [ ] #2 states connecting, live, no feed, error with retry
- [ ] #3 widget tests fail on a stub
- [ ] #4 mac.sh check green; smoke and RSS/CPU measured
<!-- AC:END -->
