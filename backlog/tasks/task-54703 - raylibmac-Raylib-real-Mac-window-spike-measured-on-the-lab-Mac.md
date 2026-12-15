---
id: TASK-54703
title: 'raylibmac: Raylib real Mac window spike (measured on the lab Mac)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T04:23:00Z'
updated_date: '2026-12-15T20:51:00Z'
labels:
  - docs
  - research
milestone: m-19
dependencies: []
priority: medium
ordinal: 52904000
card: "raylibmac"
branch: agent/raylibmac
lane: next
verified: U
evidence: "merged via queue #2856 (commit d38a2db, 2026-12-11); not verified live"
owns:
  - "experiments/raylib-mac/**"
  - "docs/research/ui-mac-window-raylib-2026-12-10.md"
  - "docs/research/data/ui-mac-raylib/**"
exclusive: []
contracts: []
result: "C raylib 5.5 window on the lab M4 Mac (built there from source in seconds) draws Live + quest strip + Vault grid with tooltip and a fragment-shader halo from the real watch API with SSE. Measured: first paint 193 to 215 ms, RSS 100 MB flat, bundle 1.96 MB (0 symlinks, ad-hoc codesign strict OK), scroll p50 13.2 / p95 14.4 ms after a batching rewrite (44 ms before), idle 1.5 percent CPU with event waiting but 32 percent with the stock loop, glow 32 percent CPU / about 90 percent GPU while animating (gate not met), pixels vs Linux 6 to 7 percent differing, over 2 levels 0.0001 percent. GL 4.1 Metal translation; no accessibility, no layout, no text input; Quests board not built. Verified on the 1x lab Mac, not on a Retina panel."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Raylib 5.5 (C) window on the lab Mac draws Live, quest strip and Vault grid with tooltip glow from the real local API
- [x] #2 Measured on the Mac: first paint, RSS, idle CPU, scroll p50/p95, bundle and codesign, glow cost
- [x] #3 Pixel diff Mac vs Linux, code size, accessibility and GL notes; doc written
<!-- AC:END -->
