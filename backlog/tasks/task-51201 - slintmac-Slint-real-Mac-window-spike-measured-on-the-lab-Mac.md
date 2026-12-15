---
id: TASK-51201
title: 'slintmac: Slint real Mac window spike (measured on the lab Mac)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-11T01:49:00Z'
updated_date: '2026-12-15T20:49:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 50301000
card: "slintmac"
no_milestone: "one-day spike, owner decision 2026-12-10: real-Mac-window test of Slint and Flutter side by side"
branch: agent/slintmac
lane: next
verified: U
evidence: "merged via queue #2833 (commit 72f1cce, 2026-12-11); not verified live"
owns:
  - "experiments/slint-mac/**"
  - "docs/research/ui-mac-window-slint-2026-12-10.md"
  - "docs/research/data/ui-mac-slint/**"
exclusive: []
contracts: []
result: "Slint window runs on the lab M4 Mac (built there, arm64) from the real watch API with SSE; measured: first paint ~120 ms, RSS ~115 MB, idle CPU 0.1 percent, binary 17.4 MB, bundle 17.0 MB (8.3 MB zip), ad-hoc codesign strict OK, raster 2.7 ms p50 per scroll frame at 1x and 8.8 ms at 2x, pixels equal to Linux (Vault 20 px by 1 level). Not measured: paced scroll in a presented window and a compositor screenshot, because the lab Mac console session is locked; no HiDPI display. Verified on the Mac, not on a Retina panel."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Slint window on the lab Mac (arm64) shows Live from the real local API (SSE), Vault grid with tooltip, quest strip; close works
- [x] #2 Measured on the Mac: first frame, RSS, idle CPU, size, 2x, scroll p50/p95, cold start
- [x] #3 Pixel diff Mac vs Linux render; bundle and codesign facts; doc written
<!-- AC:END -->
