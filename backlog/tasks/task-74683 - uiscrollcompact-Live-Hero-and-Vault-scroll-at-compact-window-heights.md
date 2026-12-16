---
id: TASK-74683
title: 'uiscrollcompact: Live, Hero and Vault scroll at compact window heights'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T21:05:00Z'
labels:
  - bot
  - bug
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74682
priority: medium
ordinal: 68909000
card: "uiscrollcompact"
branch: agent/uiscrollcompact
lane: next
verified: U
owns:
  - "ui/lib/panels/live.dart"
  - "ui/lib/panels/hero_panel.dart"
  - "ui/test"
exclusive: []
contracts: []
updated_date: '2026-12-16 21:48'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by uiresp9 (docs/ui-test-howto.md section 6): at 560x480 and 700x560 the Live card, Hero and the Vault grid are cut at the bottom; scrolling was not tested, so it is unconfirmed whether they scroll. Also at 1800x928 the last journal row is cut at the card edge and Vault leaves a large empty area under the grid. vault.dart is a HOT file: if the Vault part needs it, that part runs alone and is split into a separate card. Runs after uibuildsload (one UI worker at a time).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 At 560x480 and 700x560 Live, Hero and the Vault grid either scroll to their last row or the card states why not; a widget test at a compact height proves the last row is reachable; the matrix script (ui/tools/shotmatrix.sh) re-check is recorded in the result
<!-- AC:END -->
