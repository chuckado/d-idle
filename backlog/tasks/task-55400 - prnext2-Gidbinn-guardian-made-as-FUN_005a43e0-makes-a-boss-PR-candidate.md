---
id: TASK-55400
title: 'prnext2: Gidbinn guardian made as FUN_005a43e0 makes a boss, PR candidate'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T04:00:00Z'
updated_date: '2026-12-15T20:52:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-lab
milestone: m-18
dependencies: []
priority: medium
ordinal: 55400000
card: "prnext2"
branch: agent/prnext2
lane: next
result: "PR candidate (local only): the Gidbinn guardian is made as FUN_005a43e0 makes any boss (champion alone about a quarter of the time, else unique with 1 + difficulty mods and 3 to 6 fetishes); d2d made a mod-less unique with 2 to 7. Oracle runs FUN_005b9930 natively on a real level 78 (450 game rows, V run); d2d test before 315 mismatches, after 0; fork branch didle/gidbinn-pack-pr tip c099fb929 on the private remote only; verifier not run; not verified live"
verified: U
evidence: "merged via queue #2864 (commit 1b612fc, 2026-12-11); not verified live"
owns:
  - "docs/research/pn2-gidbinn-guardian-2026-12-10.md"
  - "docs/upstream/drafts/gidbinn-guardian-roll.md"
  - "docs/research/data/pn2-gidpack-game.txt"
  - "tools/emu/pn2_gidpack.py"
  - "tools/emu/pn2_expect.py"
  - "docs/research/data/pn2-gidpack-d2d-before.txt"
  - "docs/research/data/pn2-gidpack-d2d-after.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: after Baal credit and Meshif, the next provable d2d deviation from the survey (78-D2, the Gidbinn pack size) turned out to be one mechanism: the guardian is made by FUN_005a43e0 with the champion flag, so it can be a champion with no pack, and a unique gets mods and 3 to 6 fetishes; d2d makes a mod-less unique with 2 to 7. Done when: oracle from the real entry, differential before > 0 and after 0, local fork branch (never pushed to GitHub), draft with a how-this-could-be-wrong section.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 oracle runs FUN_005b9930 on a real level 78 with units made by the game's own code; differential before > 0 and after 0; local fork branch pushed only to the private remote; draft with attack list
<!-- AC:END -->
