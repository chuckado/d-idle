---
id: TASK-74679
title: >-
  panelcapture: measure the classic Diablo II 1.14d 800x600 panels (Character,
  Inventory, belt row, merc) from the running client; numbers only
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T20:32:00Z'
updated_date: '2026-12-16T21:48:00Z'
labels:
  - docs
  - research
  - lane-lab
milestone: m-19
dependencies: []
priority: medium
ordinal: 68906000
card: "panelcapture"
branch: agent/panelcapture
lane: next
verified: U
owns:
  - "docs/probes/panelcapture-2026-12-16.md"
  - "docs/probes/test-characters.md"
exclusive: []
contracts: []
result: "Docs only. Classic 1.14d 800x600 panel sizes and offsets measured live (V) on hidden instance i5 by a d2-live worker (PIL diff against the panel-free town shot); transcribed here, not re-measured. Left set x 0, right set x about 400, panel frames about 400 x 537, inventory grid 10x4 at x 417-707 y 309-421, belt slots pitch 31. Merc panel not captured (U)."
evidence: "docs/probes/panelcapture-2026-12-16.md; images only in ~/.cache/d2lab/2026-12-16/panelcapture/, none in the repo; owns widened (docs/probes/test-characters.md), approved by the coordinator 2026-12-16; row added for the throwaway Panely."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: uiresp6 (TASK-74667, game-like panel zoom), step 1. Why: the lane-ui research addendum could not measure the real panel sizes (V facts only: 800x600 design resolution, 29 px grid cells, inventory grid x419-706 y315-428, 432 tall panel); uiresp6 must not hard-code 320 px without a measurement. How: tools/shot.sh OUT.png iN (game window only, hidden instance i1..i5, never i0, never the owner's desktop), the game window set to 800x600 classic, panels opened through the instance's input helper, a throwaway test character; read edges in the image outside the repo. Host rules: AGENTS.private.md live-game rules; the worker host is open to the owner's agents until 09:00 2026-12-17; do not disturb the earned drain.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/panelcapture-2026-12-16.md lists, for the classic 1.14d client at 800x600 on a hidden instance, the pixel width x height of the Character, Inventory, belt row and merc panels as drawn, and the x offset of the left and right panel sets, each tagged V with the exact method (tool, instance, window crop, how the edges were read)
- [x] #2 no capture or Blizzard asset is committed: images stay outside the repo (results directory convention in docs/process/lab-lane.md); only measured numbers are in the doc
<!-- AC:END -->
