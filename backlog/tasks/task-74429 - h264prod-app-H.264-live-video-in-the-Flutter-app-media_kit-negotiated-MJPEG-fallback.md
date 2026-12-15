---
id: TASK-74429
title: >-
  h264prod-app: H.264 live video in the Flutter app (media_kit, negotiated,
  MJPEG fallback)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T01:24:00Z'
updated_date: '2026-12-15T22:32:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 68753000
card: "h264prod-app"
no_milestone: "owner decision 2026-12-13: productionise before the RC"
branch: agent/h264prod-app
lane: next
verified: U
evidence: "merged via queue #3238 (commit 441f019, 2026-12-14); verified live"
owns:
  - "ui/pubspec.yaml"
  - "ui/pubspec.lock"
  - "ui/DEPENDENCIES.md"
  - "ui/tools/mac.sh"
  - "ui/lib/main.dart"
  - "ui/lib/app.dart"
  - "ui/lib/panels/video_panel.dart"
  - "ui/lib/panels/video_parts.dart"
  - "ui/lib/panels/h264_panel.dart"
  - "ui/lib/state/video_source.dart"
  - "ui/lib/state/media_kit_backend.dart"
  - "ui/test/video_source_test.dart"
  - "ui/macos/Podfile"
  - "ui/macos/Podfile.lock"
  - "ui/macos/Flutter/Flutter-Debug.xcconfig"
  - "ui/macos/Flutter/Flutter-Release.xcconfig"
  - "ui/macos/Flutter/GeneratedPluginRegistrant.swift"
  - "ui/macos/Runner.xcodeproj/project.pbxproj"
  - "ui/macos/Runner.xcworkspace/contents.xcworkspacedata"
  - "docs/research/h264-app-2026-12-13.md"
  - "docs/research/data/h264-app"
exclusive: []
contracts: []
result: "H.264 player (media_kit, pinned) behind AutoVideoPanel with a tested MJPEG fallback table; mac.sh check green. Measured on the lab Mac, release app, focused: 16.0 % CPU (+3.8 % VideoToolbox helper) against 32.1 % for MJPEG in the same session, bundle +24 MB. Unfocused run and real-game frames not done. Verified live on the lab Mac only against a test pattern, not the game. See docs/research/h264-app-2026-12-13.md."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 media_kit pinned, DEPENDENCIES.md rows, tests and mac.sh check green
- [x] #2 H.264 player behind VideoSource seam with MJPEG fallback table tested
- [x] #3 release app CPU and bundle measured on the lab Mac
<!-- AC:END -->
