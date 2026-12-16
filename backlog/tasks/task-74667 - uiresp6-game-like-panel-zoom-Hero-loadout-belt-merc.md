---
id: TASK-74667
title: 'uiresp6: game-like panel zoom (Hero loadout, belt, merc)'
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
ordinal: 68897000
card: "uiresp6"
branch: agent/uiresp6
lane: next
verified: U
owns:
  - "ui/lib/layout/panel_zoom.dart"
exclusive: []
contracts: []
updated_date: '2026-12-16 20:55'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Needs the capture before sizing. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 and section 13 addendum. Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Step 1: capture request to the coordinator for a lab or window capture of the classic 1.14d 800x600 panels (the bot plays classic, not D2R; classic 800x600 is the reference). Zoom steps for the game-like panels; labels, order, terms unchanged; no Blizzard art. Do NOT hard-code 320 px or any size marked U in section 13; use only V facts (800x600 design resolution, fixed-size panels, 29 px grid cells, 432 px tall panel, inventory in the right half) and list in the card result what stays U. Owns is extended to the game-like panel files named by their cards (hero loadout, belt, merc) after step 1; if vault.dart is needed, run after uiresp4
<!-- AC:END -->
