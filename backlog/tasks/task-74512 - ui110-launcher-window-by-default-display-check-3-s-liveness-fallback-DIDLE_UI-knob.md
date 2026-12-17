---
id: TASK-74512
title: >-
  ui110-launcher: window by default, display check, 3 s liveness fallback,
  DIDLE_UI knob
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T02:25:00Z'
updated_date: '2026-12-15T22:38:00Z'
labels:
  - bot
  - feature
  - lane-ship
dependencies: []
priority: medium
ordinal: 68803000
card: "ui110-launcher"
no_milestone: "rc packaging"
branch: agent/ui110b
lane: next
verified: U
evidence: "merged via queue #3290 (commit 2663b2b, 2026-12-15); not verified live"
owns:
  - "cmd/didlebundle/uiapp.go"
  - "cmd/didlebundle/uiapp_test.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/openwait.go"
  - "docs/standalone-quickstart.md"
exclusive: []
contracts: []
result: "Launcher opens the window by default; Linux display check, 3 s liveness fallback (fake clock), DIDLE_UI=app|browser|auto knob with DIDLE_NO_UI alias; offline tests only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Linux needs DISPLAY or WAYLAND_DISPLAY
- [x] #2 window exit within 3 s opens the browser
- [x] #3 DIDLE_UI=app|browser|auto knob, DIDLE_NO_UI alias
<!-- AC:END -->
