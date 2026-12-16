---
id: TASK-74594
title: 'ffmpegcomment: ffmpeg.manifest comment: 9 runs reproduce the same sha256'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-16T04:06:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 68850000
card: "ffmpegcomment"
no_milestone: "tiny comment fix"
branch: agent/ffmpegcomment
lane: next
verified: U
owns:
  - "release/macos/ffmpeg.manifest"
exclusive: []
contracts: []
result: "comment only; hash unchanged; not verified live"
evidence: "release/macos/ffmpeg.manifest: comment lines only (git diff origin/main shows only '#' lines); sha256 line unchanged (grep -c, 1 match); go run ./cmd/leakcheck -mode fail: 0 hits; tools/preflight-local.sh run after commit"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Runs 49634849132 49673141318 49681183562 49690864514 49693877792 49698942330 49703364779 49707544490 49714446105, sha256 27fe5328a51d5826a6c946b9005154f1b989d3a6da0b21dd0c0c010eecc8e246 (from the coordinator, read from the job logs).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Comment names 9 runs with identical hash; hash line unchanged
- [x] #2 preflight clean; result and evidence filled
<!-- AC:END -->
