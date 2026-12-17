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
verified: live (headless Chrome, a local synthetic-frame bundle, not the game and not Waterfox)
evidence: "node internal/watch/testdata/video_poster.js internal/watch/web/panels/video/panel.js (fails on the old panel at posterStore); headless Chrome timings in docs/probes/live-feed-resume-2-2026-12-05.md"
result: "Cause: the poster of livefeed lived only in sessionStorage (empty in a new tab or window), expired after 5 min (a normal stay on the Vault) and was written only at pagehide. Now localStorage plus sessionStorage, 12 h, and a save every 3 s while live. Headless Chrome: poster on screen 200 ms after navigation (old code in the same cases: empty box until the first live picture, 0.8 s MJPEG / 1.6 to 2.1 s lossless). Not run on Waterfox or the game; the bundled web files panel.js and poster.js changed, so a new build is needed."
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
