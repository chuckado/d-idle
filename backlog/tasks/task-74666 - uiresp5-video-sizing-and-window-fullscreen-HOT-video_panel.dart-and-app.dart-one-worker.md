---
id: TASK-74666
title: 'uiresp5: video sizing and window fullscreen (HOT: video_panel.dart and app.dart, one worker)'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T19:00:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74663
  - TASK-74664
priority: medium
ordinal: 68896000
card: "uiresp5"
branch: agent/uiresp5
lane: next
verified: U
owns:
  - "ui/lib/panels/video_panel.dart"
  - "ui/lib/app.dart"
exclusive: []
contracts: []
updated_date: '2026-12-16 20:38'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Hot files video_panel.dart and app.dart. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 and section 13 addendum. Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Height-first video sizing with 2x cap; Fullscreen button live; Shell under the Navigator. Both hot files go to ONE worker in this card, which runs alone
<!-- AC:END -->
