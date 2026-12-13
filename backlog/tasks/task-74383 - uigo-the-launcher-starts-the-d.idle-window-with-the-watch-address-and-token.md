---
id: TASK-74383
title: 'uigo: the launcher starts the d.idle window with the watch address and token'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T19:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 68740000
card: "uigo"
no_milestone: "UI RC blockers B1 and B2 (docs/ui-rc.md)"
branch: agent/uigo
lane: next
verified: U
owns:
  - "cmd/didlebundle/uiapp.go"
  - "cmd/didlebundle/uiapp_test.go"
  - "cmd/didlebundle/openwait.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/background.go"
  - "docs/ui-go-side.md"
exclusive: []
result: "Launcher publishes the watch token to the per-user ui-token path (0600) and starts bin/didle-ui with DIDLE_UI_ADDR and DIDLE_UI_TOKEN_FILE; browser fallback; unit-tested, NOT verified live or with the real app"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/ui-rc.md blockers B1 (nothing writes the app's token file) and B2 (nothing starts bin/didle-ui). Done when: the launcher's open routes start the app with the real address and token file, browser fallback kept.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The launcher writes the watch token to the app's per-user token path (0600) and starts bin/didle-ui with DIDLE_UI_ADDR and DIDLE_UI_TOKEN_FILE
- [x] #2 Falls back to the browser when the bundle has no app or DIDLE_NO_UI is set
- [x] #3 Per-OS token paths and open questions documented in docs/ui-go-side.md
<!-- AC:END -->
