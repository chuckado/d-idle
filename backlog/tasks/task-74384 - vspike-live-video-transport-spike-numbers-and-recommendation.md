---
id: TASK-74384
title: 'vspike: live video transport spike (numbers and recommendation)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T19:08:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 68740000
card: "vspike"
no_milestone: "UI RC side research"
branch: agent/vspike
result: "Offline measurements at native 25 fps (synthetic frames sized like real ones, not verified live): MJPEG q72 about 69 KB per frame, 1.73 MB/s; x264 about 2.4 KB per frame. Keep MJPEG for the RC behind FrameSource with a 25 fps cap, H.264 after the RC."
lane: next
verified: U
evidence: "merged via queue #3190 (commit 0893e9b, 2026-12-13); not verified live"
owns:
  - "docs/research/video-transport-spike-2026-12-13.md"
  - "docs/research/data/video-spike"
exclusive: []
contracts: []
updated_date: '2026-12-15 19:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Research done; result: MJPEG kept for RC behind FrameSource with 25 fps cap, H.264 after RC.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Spike doc with measured numbers at the native 25 fps and a recommendation
<!-- AC:END -->
