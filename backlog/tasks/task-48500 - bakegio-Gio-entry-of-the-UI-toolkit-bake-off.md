---
id: TASK-48500
title: 'bakegio: Gio entry of the UI toolkit bake-off'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T00:50:00Z'
updated_date: '2026-12-15T20:48:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 25640100
card: "bakegio"
no_milestone: "research picture set for the native UI toolkit decision"
branch: agent/bake-gio
lane: next
verified: U
evidence: "merged via queue #2805 (commit f5fa789, 2026-12-11); not verified live"
owns:
  - "docs/research/bake-off-gio-2026-12-10.md"
  - "docs/research/data/bake-gio/"
exclusive: []
contracts: []
result: "Offline scratch build: Gio component library plus Live, Vault and Quest board at 1280x800 from the shared fixture, rendered headless on Linux and the lab Mac (deterministic; 40% of pixels differ by 1-2 levels, max 15). Not verified live (no game, no window). docs/research/bake-off-gio-2026-12-10.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Gio entry of the Flutter/Slint/Gio bake-off (owner decision 2026-12-10, natively drawn UI). Done when the three pictures, the source as text and the measurement doc are committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Live, Vault (2000-item virtualised grid with a hovered tooltip) and Quest board pictures, 1280x800, under 250 KB each
- [x] #2 a reusable component layer (Theme, Card, Button, Chip, Tooltip, ProgressBar, TabBar, Grid) with source committed as .go.txt
- [x] #3 measurements: time, lines, grid frame time, binary size, cold start, run-to-run and Linux-to-Mac pixel difference, contrast
<!-- AC:END -->
