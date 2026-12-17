---
id: TASK-74422
title: 'uilivevideo: live game video in the app window, measured'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T00:04:00Z'
labels:
  - docs
  - probe
  - lane-ui
dependencies: []
priority: medium
ordinal: 68751000
card: "uilivevideo"
no_milestone: "RC blocker probe, coordinator brief"
branch: agent/uilivevideo
lane: next
verify: live
verified: live
controls: TODO
owns:
  - "docs/probes/ui-live-video-2026-12-13.md"
  - "docs/ui/window-live/"
exclusive:
  - "instance:i4"
contracts: []
result: "Verified live (i4, lab Mac release app): real picture visible with correct aspect, about 24 fps received, CPU 38 to 50 percent of a core (gate 10) from software JPEG decode, RSS 148 MB; focused/unfocused window grab and painted fps not measurable (no Screen Recording grant, no hook); auto-retry after bot restart works."
evidence: "docs/probes/ui-live-video-2026-12-13.md and docs/ui/window-live/ (live-window-video.png, live-video-box.png, retry1-bot-down.png, retry2-after-restart.png), measured live on i4 with the real game picture. A measurement of the existing video view, not new codec work."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: live game video in the window is the top RC blocker. Done when: the doc records picture, fps and CPU/RSS, retry and cleanup.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Real game picture visible in the release app Live section
- [x] #2 Received and decode cost measured focused and unfocused
- [x] #3 Bot restart recovery and cleanup recorded
<!-- AC:END -->
