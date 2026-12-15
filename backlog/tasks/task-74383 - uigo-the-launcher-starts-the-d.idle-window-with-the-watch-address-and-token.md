---
id: TASK-74383
title: 'uigo: the launcher starts the d.idle window with the watch address and token'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T19:00:00Z'
updated_date: '2026-12-15T21:25:00Z'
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
evidence: "merged via queue #3183 (commit e428863, 2026-12-13); not verified live"
owns:
  - "cmd/didlebundle/uiapp.go"
  - "cmd/didlebundle/uiapp_test.go"
  - "cmd/didlebundle/openwait.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/background.go"
  - "docs/ui-go-side.md"
  - "internal/watch/capture.go"
  - "internal/watch/video_test.go"
  - "cmd/d2bot/ladder.go"
  - "internal/watch/glance.go"
  - "internal/watch/glance_test.go"
  - "internal/watch/testdata/glance/*"
  - "internal/watch/update.go"
  - "internal/watch/update_test.go"
  - "internal/didleupdate/adapter.go"
  - "internal/didleupdate/adapter_test.go"
  - "cmd/d2dview/frames.go"
  - "cmd/d2dview/pacing_test.go"
  - "cmd/d2dview/fps_test.go"
  - "cmd/didlebundle/plan.go"
  - "cmd/didlebundle/tapvideo_test.go"
  - "cmd/didlebundle/drift_test.go"
exclusive: []
result: "Launcher publishes the watch token to the per-user ui-token path (0600) and starts bin/didle-ui with DIDLE_UI_ADDR and DIDLE_UI_TOKEN_FILE; browser fallback; unit-tested, NOT verified live or with the real app. Also: live video default 25 fps and no silent 2 fps fallback without ffmpeg; glance bucketSeconds; update settings channel and data_dir"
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
