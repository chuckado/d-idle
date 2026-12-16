---
id: TASK-74668
title: 'uiresp7: density and text scale'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T19:01:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74663
priority: medium
ordinal: 68898000
card: "uiresp7"
branch: agent/uiresp7
lane: next
verified: U
owns:
  - "ui/lib/theme/tokens.json"
  - "ui/lib/settings"
exclusive: []
contracts: []
updated_date: '2026-12-16 20:48'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Read ui/lib/theme and the Settings panel first; fix owns to the real paths. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 and section 13 addendum. Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Density by window class with a user override in Settings; text scaler clamp; a 1.5x text-scale test
<!-- AC:END -->
