---
id: TASK-74663
title: 'uiresp2: window class, centering, caps (shell only)'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T18:59:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68893000
card: "uiresp2"
no_milestone: "responsive layout cards, owner GO 2026-12-16"
branch: agent/uiresp2
lane: next
verified: U
owns:
  - "ui/lib/panels/shell.dart"
  - "ui/lib/layout/window_class.dart"
  - "ui/lib/theme/tokens.json"
exclusive: []
contracts: []
updated_date: '2026-12-16 19:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Shell only. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 (and section 13 addendum). Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 WindowClass provider; content Align(topCenter) with per-type cap; sidebar thresholds from the section 11 table; widget tests at 700/900/1300/1800 px
<!-- AC:END -->
