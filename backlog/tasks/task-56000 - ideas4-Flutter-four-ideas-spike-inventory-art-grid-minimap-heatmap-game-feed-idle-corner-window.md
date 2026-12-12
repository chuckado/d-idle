---
id: TASK-56000
title: 'ideas4: Flutter four-ideas spike (inventory art grid, minimap heatmap, game feed, idle corner window)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-11T05:00:00Z'
updated_date: '2026-12-11T05:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 5600000
card: "ideas4"
no_milestone: "owner chose Flutter 2026-12-10; this checks four design ideas against it"
branch: agent/ideas4
lane: next
verified: U
owns:
  - "docs/research/flutter-four-ideas-spike-2026-12-10.md"
  - "docs/research/data/ui-flutter-ideas/"
  - "experiments/flutter-ideas/"
exclusive: []
contracts: []
evidence: "built and ran on the lab Mac mini only; art decoded at runtime from the owner's own install on the worker host, outside the repo"
result: "All four ideas built and run on the lab Mac mini (not on the owner's Mac): inventory grid with game art from the bot's art route (works), heatmap minimap 60 fps (works), MJPEG game feed (works with caveats: decode is 33 % of a core at 30 fps), idle corner window (works with caveats: macOS only, drag and Spaces behaviour not exercised). RSS 115 to 138 MB against the 250 MB gate; at rest 0.0 to 0.03 % CPU. No game art in the repo. Not verified on a real bot."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
One-day spike: build the inventory art grid, the heatmap minimap, the embedded game feed and the idle corner window in Flutter, measure them against the effects budget and the 250 MB gate, and report where the widget model fought the idea.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 The four ideas run on the lab Mac; per-idea verdict, effort and friction written up with V/U tags
- [x] #2 Doc and in-app pictures committed (no game art in the repo); preflight clean
<!-- AC:END -->
