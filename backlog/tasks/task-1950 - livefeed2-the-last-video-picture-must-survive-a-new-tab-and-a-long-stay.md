---
id: TASK-1950
title: 'livefeed2: the last video picture survives a new tab and a long stay'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T16:00:00Z'
labels:
  - watch
  - bug
  - lane-api
dependencies: []
priority: medium
ordinal: 758000
card: "livefeed2"
no_milestone: "owner bug report"
branch: agent/livefeed2
lane: next
verified: U
evidence: "go test -p 1 -count=1 -run 'TestVideoPanel' ./internal/watch: PASS; docs/probes/live-feed-resume-2-2026-12-05.md (headless Chrome timings, read only); Waterfox and real feed not run"
result: "Offline-proven part (2026-12-17): poster.js uses localStorage plus sessionStorage (posterStore), POSTER_MAX_AGE 12 h, SAVE_EVERY 3000 ms; TestVideoPanelKeepsLastPicture (node testdata/video_poster.js against panel.js) passes. The headless Chrome before/after timings (poster at ~200 ms vs empty box until 0.8 s MJPEG / 1.6 to 2.1 s lossless) are in docs/probes/live-feed-resume-2-2026-12-05.md, read not re-run here; they were taken on a synthetic-frame bundle, so verified is U rather than live. Still needs (AC3): owner's Waterfox on the real game feed, new tab and Vault stay over 5 min, poster visible at once."
controls: "poster is best effort: storage denied or an over-12-hour or non-image poster means the old empty box"
owns:
  - "internal/watch/web/panels/video/poster.js"
  - "internal/watch/web/panels/video/panel.js"
  - "internal/watch/testdata/video_poster.js"
  - "docs/probes/live-feed-resume-2-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner: Vault to Live still shows the empty placeholder. Find the cause by measurement and fix it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cause measured in a browser, with before/after times
- [x] #2 node test fails first, passes now
- [ ] #3 check on the owner's Waterfox and the real game feed
<!-- AC:END -->
