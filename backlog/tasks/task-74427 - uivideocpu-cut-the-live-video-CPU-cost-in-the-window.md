---
id: TASK-74427
title: 'uivideocpu: cut the live video CPU cost in the window'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T00:42:00Z'
updated_date: '2026-12-15T22:31:00Z'
labels:
  - watch
  - feature
milestone: m-19
dependencies: []
priority: medium
ordinal: 68752000
card: "uivideocpu"
branch: agent/uivideocpu
lane: next
verified: U
evidence: "merged via queue #3232 (commit 4bd0de2, 2026-12-14); not verified live"
owns:
  - "ui/lib/panels/video_panel.dart"
  - "ui/lib/state/video_model.dart"
  - "ui/test/video_panel_test.dart"
  - "docs/research/video-cpu-2026-12-13.md"
  - "docs/research/data/video-cpu/"
result: "Lab Mac release build, same MJPEG harness: 45.7 -> 36.6 % of a core focused, 60.0 -> 41.6 % unfocused (gate 10 % not met; software JPEG decode is the floor). Repaint only the picture, scaled decode at shown size (1x displays only). Synthetic 800x600 stream, not a real game. mac.sh check green."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Per-frame repaint touches only the picture; panel rebuilds only when its state words change
- [x] #2 Scaled JPEG decode where the picture is shown below the source size, never upscaled
- [x] #3 Before/after CPU measured on the lab Mac with the same harness, in docs/research/video-cpu-2026-12-13.md
- [x] #4 mac.sh check green
<!-- AC:END -->
