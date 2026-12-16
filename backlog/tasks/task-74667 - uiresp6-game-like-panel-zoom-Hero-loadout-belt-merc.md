---
id: TASK-74667
title: 'uiresp6: game-like panel zoom (Hero loadout, belt, merc)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T19:01:00Z'
updated_date: '2026-12-16T21:16:00Z'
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
  - "ui/test/panel_zoom_test.dart"
exclusive: []
contracts: []
partial: true
partial_reason: "only the helper and widget (ui/lib/layout/panel_zoom.dart, ui/test/panel_zoom_test.dart); Hero panel is a bars panel with no fixed design size, so it does not adopt; inventory grid, belt and merc panels adopt in follow-up cards"
result: "merged, not verified live. zoomStepFor/PanelZoom pick the largest step whose scaled design size fits, never below 1x (below 1x the widget scales down to fit). Stays U: the zoom steps (1, 1.25, 1.5, 2, 2.5, 3), merc panel size (not encoded), a square 29 px cell (measured pitch 29 x 28). Measured V numbers (halfPanelHeight 537, grid 290x112, pitches) supersede the earlier text-read 432 px and grid-y facts. No panel adopts PanelZoom yet (documented, tested building block; adoption to be proposed after uiresp9)."
evidence: "cd ui; flutter test test/panel_zoom_test.dart test/tripwire_source_test.dart: all passed; flutter analyze and dart format clean; owns widened for ui/test/panel_zoom_test.dart, approved by the coordinator 2026-12-16"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Needs the capture before sizing. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 and section 13 addendum. Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Step 1: capture request to the coordinator for a lab or window capture of the classic 1.14d 800x600 panels (the bot plays classic, not D2R; classic 800x600 is the reference). Zoom steps for the game-like panels; labels, order, terms unchanged; no Blizzard art. Do NOT hard-code 320 px or any size marked U in section 13; use only V facts (800x600 design resolution, fixed-size panels, 29 px grid cells, 432 px tall panel, inventory in the right half) and list in the card result what stays U. Owns is extended to the game-like panel files named by their cards (hero loadout, belt, merc) after step 1; if vault.dart is needed, run after uiresp4
<!-- AC:END -->
