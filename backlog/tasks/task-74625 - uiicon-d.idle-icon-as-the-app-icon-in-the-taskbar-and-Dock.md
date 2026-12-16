---
id: TASK-74625
title: 'uiicon: d.idle icon as the app icon in the taskbar and Dock'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T16:48:00Z'
labels:
  - watch
  - bug
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68871000
card: "uiicon"
lane: next
verified: U
owns:
  - "ui/macos/Runner/Assets.xcassets"
  - "ui/linux/runner"
  - "ui/linux/CMakeLists.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner report 2026-12-16: the UI needs the d.idle icon on its taskbar icon. Facts: ui/macos AppIcon.appiconset exists but its 256 px file differs (md5) from assets/branding/final/icon-256.png; ui/linux/runner sets no icon (grep). Use the branding icon set; name styling is d.idle with a lowercase d. A change of ui/pubspec.yaml or lock needs its own card. Window checks only on the lab Mac via ui/tools/mac.sh or under tools/guirun.sh.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The Flutter UI shows the d.idle icon (assets/branding/final/icon.svg and icon-*.png) as its window and taskbar or Dock icon on macOS and Linux; no Flutter default icon
- [ ] #2 Says which platforms were looked at in a window and which are U (Windows has no ui/windows folder yet)
<!-- AC:END -->
