---
id: TASK-1621
title: 'clips: Andariel fight clips and anatomy'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T14:01:00Z'
updated_date: '2026-12-04T23:46:00Z'
labels:
  - d2d
  - d2d-measure
  - unverified-live
  - lane-ops
dependencies: []
priority: medium
ordinal: 732000
card: "clips"
no_milestone: "owner side request, one-off measurement"
branch: agent/clips
lane: next
verified: live
result: "8 arena cells recorded with a passive screenshot tap (cmd/clipstap), clips and index in the lab clips dir; 2 of 8 have no fight (board gates held the boss). Cause: for the Paladin the damage and heal clocks are within 1.1 to 1.9 (heal 0 to 87, chicken-first blocks potions), for the default Sorceress damage (20 dps vs 1024 life). Arena kit on main loses its pack potions (clearinv after potions). Recorded live on the lab d2d (V frames), CHEATED setup, one seed, mechanics only. Re-encode of the existing frames only (tools/clips/encode2.py), no new runs. In the pictures the hero equipment looked empty, but the setup ledger shows item equip for 6 slots; no new run to prove it (U)."
evidence: "docs/research/andariel-fight-anatomy-2026-12-04.md"
verify: live
controls: "re-encode of recorded frames only; one seed per cell, CHEATED setup, mechanics not balance"
owns:
  - "cmd/clipstap/main.go"
  - "docs/research/andariel-fight-anatomy-2026-12-04.md"
  - "tools/clips/fightlog.py"
  - "tools/clips/series.py"
  - "tools/clips/encode.py"
  - "tools/clips/encode2.py"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked why clvl about 20 seems needed for Andariel (monster level 12) and wants watchable clips. Done when: 8 clips (Paladin and Sorceress, clvl 14/16/18/20) plus the anatomy doc with numbers.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Eight Andariel fight clips (Paladin and Sorceress, clvl 14/16/18/20) exist under the lab clips dir with index.md
- [x] #2 docs/research/andariel-fight-anatomy-2026-12-04.md answers squishy vs damage vs other with numbers, V/S/U tagged
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
