---
id: TASK-41410
title: 'capcheck: Paladin and Sorceress plan tables of the 0.1.6 rc against the per-skill cap'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T19:00:00Z'
updated_date: '2026-12-10T19:30:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4141000
card: "capcheck"
no_milestone: "one-off research for the 0.1.7 cut decision"
branch: agent/capcheck
lane: next
verified: U
owns:
  - "docs/research/skillcap-paladin-sorc-2026-12-10.md"
exclusive: []
contracts: []
evidence: "plan tables read at 1767faa24, replayed against clvl >= reqlevel + points held; cross-checked with data/build-cap-ratchet.json and decomp71"
result: "0.1.7 evidence NOT affected: default Paladin (paladin-normal30-v2) clean to clvl 30; default Sorceress (sorceress_normal30_atk) breaks only at clvl 20 to 22 (Fire Ball one point late, caught up at 23, bot holds the refused point, nothing stuck), above every Andariel record (clvl 18 to 19). Fix in 0.1.8: move one Fire Ball point from clvl 20 to 23; changes the config hash (tables_hash). Opt-in hammerdin tables break hard from clvl 18. Docs only, by script and by reading; no game."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Check every Paladin and Sorceress plan table the 0.1.6 rc can select against the per-skill cap, say what the bot does at a refused point, compare with the 0.1.7 evidence.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Tables selectable for Paladin and Sorceress listed with default and first break
- [x] #2 Bot behaviour at a refused point read from the code
- [x] #3 0.1.7 evidence compared and a recommendation given
<!-- AC:END -->
