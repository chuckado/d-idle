---
id: TASK-74424
title: 'h264proto: H.264 live video prototype'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T00:17:00Z'
updated_date: '2026-12-15T22:31:00Z'
labels:
  - watch
  - research
milestone: m-19
dependencies: []
priority: medium
ordinal: 68752000
card: "h264proto"
branch: agent/h264proto
lane: next
verified: U
evidence: "merged via queue #3233 (commit 19ab469, 2026-12-14); not verified live"
result: "H.264 prototype built and measured on the lab Mac (not the real game, no live game run): relay internal/watch/h264 + cmd/h264serve (fake-ffmpeg tests pass), media_kit player in experiments/h264proto: 12.8 pct focused / 12.0 unfocused (+3.6 VideoToolbox helper) vs MJPEG 38 to 50 pct, RSS 150 MB, latency about 180 ms, bundle +22 MB, libs LGPL (no GPL). Recommendation: productionise after the RC; notarization untested. Doc docs/research/h264-prototype-2026-12-13.md."
owns:
  - "internal/watch/h264"
  - "cmd/h264serve"
  - "experiments/h264proto"
  - "docs/research/h264-prototype-2026-12-13.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the MJPEG path costs 38 to 50 pct of a core in the Flutter app against a 25 pct gate; owner asked for an H.264 prototype off the RC path. Done when: relay, player prototype, measurements and a recommendation doc exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Go relay route (fMP4 and TS) with fake-ffmpeg tests
- [x] #2 Mac prototype measured: CPU, RSS, latency, bundle, licences
- [x] #3 Doc with results table vs MJPEG and recommendation
<!-- AC:END -->
