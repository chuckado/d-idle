---
id: TASK-74558
title: 'uinotice: the UI settings or about view shows a not-affiliated notice'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T14:54:00Z'
labels:
  - ops
  - chore
  - lane-ui
dependencies: []
priority: low
ordinal: 68828000
card: "uinotice"
no_milestone: "licence follow-up, owner 2026-12-14"
branch: agent/uinotice
lane: next
verified: U
owns:
  - "ui/lib/panels/settings.dart"
  - "ui/test/settings_test.dart"
exclusive: []
contracts: []
result: "About block at the bottom of the settings view (settings.dart) with the not-affiliated notice; widget test added (settings_test.dart, 18 pass on Linux and on the lab Mac via ssh flutter test). Render verified live on the lab Mac with a temporary build that put the block first (committed placement is the bottom of the scroll, below the fold in a 800-928 px window). Existing 'offline' finder in one test narrowed to find.text."
partial: true
partial_reason: "box #2: the screenshot is only from a temporary build with the About block moved up; the committed layout has the notice below the fold at 800-928 px (owner of the lane kept the bottom placement). The widget test half of #2 ran via the lab Mac."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-14 (delegated): keep the names d.idle and didle-ui, use Diablo II and Blizzard nominatively only, show a not-affiliated notice. Not a hot file (settings.dart). The trademark mark search before the first non-owner tester is the owner's task, not this card. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the settings or licences view shows a short notice: d.idle is an unofficial offline tool, not affiliated with or endorsed by Blizzard Entertainment; Diablo is a trademark of its owner; a widget test checks the text is shown
- [ ] #2 screenshot proof per lanes/ui/CLAUDE.md; flutter test for the new test only via ui/tools/mac.sh
<!-- AC:END -->
