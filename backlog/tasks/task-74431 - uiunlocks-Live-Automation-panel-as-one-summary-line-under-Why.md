---
id: TASK-74431
title: 'uiunlocks: Live Automation panel as one summary line under Why'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T01:36:00Z'
updated_date: '2026-12-15T22:31:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 68753000
card: "uiunlocks"
no_milestone: "owner decision 2026-12-13, small UI change"
branch: agent/uiunlocks
lane: next
result: "Automation panel is one summary line under Why (narrow layout: Why and the line sit above the video); list behind a Show all button. mac.sh check green, real-window shot at 800x592 read, line visible. The fixture viewer does not serve GET /api/automation on main, so the shot used a throwaway stand-in proxy."
verified: U
evidence: "merged via queue #3236 (commit 0332839, 2026-12-14); not verified live"
owns:
  - "ui/lib/panels/unlocks.dart"
  - "ui/lib/panels/live.dart"
  - "ui/test/uipanels_test.dart"
  - "ui/test/live_unlocks_golden_test.dart"
  - "ui/test/goldens/macos/live_unlocks_1280.png"
  - "ui/test/goldens/macos/live_unlocks_800.png"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Automation panel is one collapsed summary line directly under Why, list behind a button
- [x] #2 goldens at 1280x800 and 800x592 and real-window shot at 800x592 show the line without scrolling
<!-- AC:END -->
