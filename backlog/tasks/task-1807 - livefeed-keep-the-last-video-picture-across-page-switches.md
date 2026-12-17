---
id: TASK-1807
title: 'livefeed: keep the last video picture across page switches'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T14:38:00Z'
labels:
  - watch
  - bug
  - unverified-live
  - lane-api
dependencies: []
priority: medium
ordinal: 757000
card: "livefeed"
no_milestone: "owner bug report"
branch: agent/livefeed
lane: next
verified: U
evidence: "node internal/watch/testdata/video_poster.js (fails on the old panel, passes now); go test ./internal/watch -run Video; existing 4 video node tests unchanged"
result: "The video panel saves its newest picture in sessionStorage when the page is left and paints it dimmed at mount until the first live picture (poster.js). Cause read from code: each page is a full page load, so the stream closes on pagehide and restarts cold behind an empty box. NOT measured live in a browser on a lab bundle; before/after in ms not taken (docs/probes/live-feed-resume-2026-12-05.md)."
controls: "poster is best effort: no storage, a stale (over 5 min) or non-image poster means the old empty box"
owns:
  - "internal/watch/web/panels/video/poster.js"
  - "internal/watch/web/panels/video/panel.js"
  - "internal/watch/web/panels/video/panel.css"
  - "internal/watch/testdata/video_poster.js"
  - "internal/watch/watchlayout_test.go"
  - "docs/probes/live-feed-resume-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 poster of the last picture painted at mount, test fails first
- [ ] #2 live check on a lab bundle with a browser (Live -> Vault -> Live)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
