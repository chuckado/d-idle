---
id: TASK-74395
title: 'uiwindow: first real-window run of the Flutter app on the lab Mac'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T20:43:00Z'
labels:
  - watch
  - probe
milestone: m-19
dependencies: []
priority: medium
ordinal: 68743000
card: "uiwindow"
branch: agent/uiwindow
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/ui-window-run-2026-12-13.md"
  - "docs/ui/window-rc"
  - "ui/tools"
  - "ui/lib/app.dart"
  - "ui/lib/shot.dart"
  - "docs/ui-rc.md"
  - "ui/macos/Runner/MainFlutterWindow.swift"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Local ad hoc app and dmg build, sign and verify on the lab Mac (ui/tools/mac.sh)
- [ ] #2 Screenshots of every shell section at 1280x800 and 800x560, bugs listed and small ones fixed
- [ ] #3 gates.sh on the release build, fullscreen, keyboard, resize, failed-connection banners
- [ ] #4 App shown against recorded real-bot replies
<!-- AC:END -->
