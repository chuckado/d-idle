---
id: TASK-74669
title: 'uiresp8: native minimum window size'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T19:01:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68899000
card: "uiresp8"
branch: agent/uiresp8
lane: next
verified: U
owns:
  - "ui/macos/Runner"
  - "ui/linux/runner"
exclusive: []
contracts: []
updated_date: '2026-12-16 20:55'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Not a ui/lib change. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 and section 13 addendum. Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Window cannot shrink below the minimum; no maximum. Read the macOS and Linux runner files first and narrow owns to the files actually edited. No dependency, may run any time
<!-- AC:END -->
