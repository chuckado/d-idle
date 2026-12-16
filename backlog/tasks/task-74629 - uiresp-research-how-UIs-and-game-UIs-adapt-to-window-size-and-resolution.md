---
id: TASK-74629
title: 'uiresp: research how UIs and game UIs adapt to window size and resolution'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T16:49:00Z'
updated_date: '2026-12-16T17:50:00Z'
labels:
  - docs
  - research
  - lane-ui
milestone: m-19
dependencies: []
priority: high
ordinal: 68875000
card: "uiresp"
lane: next
verified: U
branch: agent/uiresp
result: "Research note written (docs/research/ui-responsive-layout-2026-12-16.md): size classes, reflow/scale/cap, game-UI section, card list. Docs only; not verified live (nothing run in app or game)."
evidence: "WebFetch of Android, Flutter, Microsoft, MDN, Unity, Unreal, VS Code pages; tools/preflight-local.sh"
owns:
  - "docs/research/ui-responsive-layout-2026-12-16.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner report 2026-12-16: the UI is not responsive when the window is resized or full screen; it stretches or leaves dead space. Do a ton of research on how UIs and game UIs adjust to resolution and scale. Docs only, no game, no code. Consumer: the implementation cards cut from the recommendation (first: uiresp2). Baseline to read: ui/lib/panels/shell.dart, ui/lib/panels/live.dart, hero_panel.dart and docs/ui-design-system.md section on breakpoints (web layout rules the Flutter app should follow or deliberately leave).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research note covers at least: breakpoint and container-query layout, reflow versus scale, anchored HUD regions and safe areas, min/max content widths and max-width columns, density modes, DPI and text scaling, ultrawide and full-screen handling, with 10 or more named sources (apps and games, e.g. Diablo IV, Path of Exile, Steam, Flutter LayoutBuilder and adaptive guides, Material window size classes), each tagged by how it was read
- [x] #2 A recommendation for the d.idle Flutter UI: window size classes, what reflows, what scales, what is capped, how the Live video and Vault grid behave, and a card list (owns, order); no code
<!-- AC:END -->
