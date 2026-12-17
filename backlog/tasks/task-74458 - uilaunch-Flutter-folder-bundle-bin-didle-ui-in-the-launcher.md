---
id: TASK-74458
title: 'uilaunch: Flutter folder bundle bin/didle-ui/ in the launcher'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T17:07:00Z'
updated_date: '2026-12-15T22:35:00Z'
labels:
  - bot
  - feature
  - lane-ship
milestone: m-19
dependencies: []
priority: medium
ordinal: 68763000
card: "uilaunch"
branch: agent/uilaunch
lane: next
verified: U
evidence: "merged via queue #3264 (commit 5d8ff80, 2026-12-14); not verified live"
owns:
  - "cmd/didlebundle/uiapp.go"
  - "cmd/didlebundle/uiapp_test.go"
  - "cmd/didlebundle/libcheck.go"
  - "cmd/didlebundle/main.go"
exclusive: []
contracts: []
result: "Launcher finds and starts bin/didle-ui/didle-ui[.exe] in its folder on linux/windows, library hint for GTK3/libmpv, browser fallback kept. Offline tests only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Flutter UI ships on Linux/Windows as the folder bin/didle-ui/ (owner 2026-12-14); the launcher assumed one file. Done when: both criteria hold; tests offline, not run on a real Flutter bundle (U).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 uiAppPath finds bin/didle-ui/didle-ui[.exe] on linux/windows, starts it in that folder, macOS and the browser fallback unchanged
- [x] #2 GTK3/libmpv missing-package hint on Linux
<!-- AC:END -->
