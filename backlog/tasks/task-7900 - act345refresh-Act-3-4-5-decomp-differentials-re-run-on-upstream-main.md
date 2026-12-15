---
id: TASK-7900
title: 'act345refresh: Act 3, 4 and 5 decomp differentials re-run on upstream main'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T16:00:00Z'
updated_date: '2026-12-07T17:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 790000
card: "act345refresh"
no_milestone: "follows the Act 3, 4 and 5 fidelity audits (act3fid, act4fid, act5fid) and the Act 1 refresh"
branch: agent/act345refresh
lane: next
verified: U
owns:
  - "docs/research/act345-refresh-upstream-main-2026-12-07.md"
  - "tools/emu/ar345_replay.sh"
  - "tools/emu/ar345_up_noroom.sh"
  - "tools/emu/a4_chart.py"
  - "tools/research/act3_chart_gen.py"
  - "tools/research/check_act3_chart.py"
  - "docs/research/data/act3-fidelity-chart.json"
  - "docs/research/data/act4-fidelity-chart.json"
  - "docs/research/data/fidelity-chart-act1-2.json"
evidence: "tools/emu/ar345_replay.sh on upstream main 32caac449, seed 20261207, 3,000 fresh game.exe cases for 83 AIs of Acts 3 to 5; mode rate, boss level, get-hit length, Baal oracles, El side-part oracles run fresh"
result: "Act 3, 4, 5 think replay re-run on upstream main: Arach, Fetish, Diablo, Imp Ride 0 of 3,000 (fixed upstream or replay feed); Will-o-Wisp 0 on reachable scenes; Ancient, Wraith, Putrid Defiler 3, Generic Spawner 3, Catapult Spotter 5 remain as generator artifacts (I). Mosquito skill and El mana, stamina, stun drains are ported upstream with their own oracles (0 differ on fresh cases). Act 3 chart 0 DEVIATES (was 5), Act 4 chart 0 (was 1), Act 5 unchanged. Verified by running game.exe code under the emulator on the worker host; no live game."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Re-run the Act 3, 4 and 5 differentials that produced the fidelity audits' deviation rows against upstream main; record per-row verdicts in a new dated doc and update the charts where a verdict changed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Think replay (83 AIs), mode rate, boss level, get-hit length and the upstream Baal and side-part oracles re-run with a fresh seed on upstream main
- [x] #2 Per-row verdicts (still differs / fixed upstream / newly differs) in docs/research/act345-refresh-upstream-main-2026-12-07.md
- [x] #3 Act 3 and Act 4 charts and their generator and checker updated for the rows that left DEVIATES
<!-- AC:END -->
