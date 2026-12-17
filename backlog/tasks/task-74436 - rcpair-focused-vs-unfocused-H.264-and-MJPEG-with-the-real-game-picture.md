---
id: TASK-74436
title: 'rcpair: focused vs unfocused H.264 and MJPEG with the real game picture'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-14T02:40:00Z'
labels:
  - docs
  - probe
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68756000
card: "rcpair"
result: "Pair measured on the release app, verified live: H.264 16.4 % app CPU (20.2 % with the decode helper) focused and unfocused, MJPEG 35.7 / 39.2 %, RSS <= 153 MB; H.264 passes the 25 % gate, MJPEG fails. fps cap and latency not measurable without an app hook (proposal in docs/probes/ui-rc-pair-2026-12-14.md)."
branch: agent/rcpair
lane: next
verify: live
verified: live
controls: TODO
owns:
  - "docs/probes/ui-rc-pair-2026-12-14.md"
  - "docs/ui/window-final/"
exclusive:
  - "instance:i4"
contracts: []
evidence: "docs/probes/ui-rc-pair-2026-12-14.md (table H.264 and MJPEG, focused and unfocused) and docs/ui/window-final/pair-h264-live.png, pair-mjpeg-live.png. Measurement probe on i4, live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Table H.264 and MJPEG x focused and unfocused (app CPU, helper, RSS, bytes/s) with gate verdicts
- [x] #2 Real-picture PNGs read, V/U tags, decode-rate hook proposal
<!-- AC:END -->
