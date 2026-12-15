---
id: TASK-7600
title: 'act1refresh: Act 1 decomp differentials re-run on upstream main'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T15:00:00Z'
updated_date: '2026-12-07T16:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 760000
card: "act1refresh"
no_milestone: "follows the Act 1 fidelity audit (monfid1)"
branch: agent/act1refresh
lane: next
verified: U
owns:
  - "docs/research/act1-refresh-upstream-main-2026-12-07.md"
  - "docs/research/priorart/upstream-act1-issue-final-2026-12-06.md"
  - "tools/emu/ar1_patch.py"
  - "tools/emu/ar1_replay.sh"
evidence: "tools/emu/ar1_replay.sh on upstream main 32caac449, seeds 20261204/20261206/20261207, 3,000 fresh game.exe cases per AI; control with the old target-life feed reproduces Fetish 14 (seed 20261204)"
result: "Act 1 think replay re-run on upstream main: Arach, Foul Crow Nest, Skeleton Mage, Vampire, Fetish all 0 of 3,000 (fresh seed); the Fetish 14 and 16 were a replay-feed artifact fixed upstream in the test (70a2d11), reproduced with a control. Mode rate 100,000 and get-hit length 110,836 cases 0 differ. Held issue draft gets a status note, still DRAFT HOLD, nothing posted. Verified by running game.exe code under the emulator on the worker host; no live game."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Re-run the Act 1 differentials that produced the fidelity audit's deviation rows against upstream main; record per-row verdicts in a new dated doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Upstream main built and the Act 1 think replay, mode rate and get-hit length oracles re-run with fresh seeds
- [x] #2 Per-row verdicts (still differs / fixed upstream / newly differs) in docs/research/act1-refresh-upstream-main-2026-12-07.md
- [x] #3 Held issue draft carries a short status note, still DRAFT HOLD
<!-- AC:END -->
