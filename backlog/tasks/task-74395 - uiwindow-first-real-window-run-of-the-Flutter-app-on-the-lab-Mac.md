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
verified: live
partial: true
partial_reason: "AC3 not fully met: fullscreen of the live view and Tab/Enter in the real window not driven (window not active, no Accessibility); covered by widget tests"
result: "Verified live on the lab Mac (no game): ad hoc app and dmg build and verify (mac.sh cleared of CI for the local sign), all nine sections shot at 1280 and 800, gates.sh PASS (idle CPU 0.1 to 0.7 %, RSS 131 to 144 MB), both failed-connection banners, resize, recorded real-bot replies in the window. Fixed: Live, Hero, Characters, Orders scroll in a small window. Not verified: fullscreen, keyboard in the window. Doc: docs/probes/ui-window-run-2026-12-13.md"
controls: "free: window run on the lab Mac, no game, no bot; fixture and recorded-reply servers"
owns:
  - "docs/probes/ui-window-run-2026-12-13.md"
  - "docs/ui/window-rc"
  - "ui/tools"
  - "ui/lib/app.dart"
  - "ui/lib/shot.dart"
  - "ui/lib/main.dart"
  - "docs/ui-rc.md"
  - "ui/macos/Runner/MainFlutterWindow.swift"
exclusive: []
contracts: []
evidence: "docs/probes/ui-window-run-2026-12-13.md and the screenshots in docs/ui/window-rc/ (every section at 1280 and 800, banners, resize). Fullscreen and Tab/Enter in the real window not driven (window not active, no Accessibility); covered by widget tests only."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Local ad hoc app and dmg build, sign and verify on the lab Mac (ui/tools/mac.sh)
- [x] #2 Screenshots of every shell section at 1280x800 and 800x560, bugs listed and small ones fixed
- [ ] #3 gates.sh on the release build, fullscreen, keyboard, resize, failed-connection banners
- [x] #4 App shown against recorded real-bot replies
<!-- AC:END -->
