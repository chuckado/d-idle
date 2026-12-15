---
id: TASK-53101
title: 'macrerun: Slint vs Flutter real Mac window re-run (unlocked console)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-11T03:13:00Z'
updated_date: '2026-12-15T20:50:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 50304000
card: "macrerun"
no_milestone: "owner follow-up to the slintmac and fluttermac spikes, console unlocked 2026-12-10"
branch: agent/macrerun
lane: next
verified: U
evidence: "merged via queue #2843 (commit fe7a916, 2026-12-11); not verified live"
owns:
  - "experiments/slint-mac/**"
  - "experiments/flutter-mac/**"
  - "experiments/macrerun/**"
  - "docs/research/ui-mac-window-rerun-2026-12-10.md"
  - "docs/research/data/ui-mac-rerun/**"
exclusive: []
contracts: []
result: "Re-run on the lab Mac with the console unlocked (1x display, no 2x available). Paced scroll interval p50/p95: Slint FemtoVG 9.9/13.4 ms, Flutter Metal 10.0/13.2 ms, Slint software has no per-frame hook (100 fps counter only). RSS 60 s: Slint 114 MB, Flutter 120 to 146 MB. First paint Slint 116 to 143 ms software, Flutter 19 to 27 ms in-app (223 ms exec to frame). Window pixels vs Linux: Slint software 0 percent, Slint FemtoVG 65 to 69, Flutter Metal 58 to 69 (GPU vs CPU path; Mac CPU vs Linux CPU is 3 to 4). Hover, resize, close verified via toolkit hooks; real click, compositor screenshot (Screen Recording missing) and Retina not measured. Verified on the lab Mac."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the locked console blocked paced scroll, window pictures and interaction checks in the first Slint and Flutter Mac spikes. Done when: the re-run numbers and pictures are in docs/research/ui-mac-window-rerun-2026-12-10.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Paced scroll p50/p95, RSS over 60 s and first paint for Slint and Flutter on the lab Mac
- [x] #2 Window pixel comparison and 2x status, hover, resize, close checks
- [x] #3 Doc and data committed, preflight-local clean
<!-- AC:END -->
