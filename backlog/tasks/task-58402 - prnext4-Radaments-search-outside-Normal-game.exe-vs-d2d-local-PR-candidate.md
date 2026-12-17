---
id: TASK-58402
title: >-
  prnext4: Radament's search outside Normal, game.exe vs d2d (local PR
  candidate)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T13:46:00Z'
updated_date: '2026-12-15T20:57:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-lab
dependencies: []
priority: medium
ordinal: 58302000
card: "prnext4"
no_milestone: "one-off research note"
branch: agent/prnext4
lane: next
verified: U
evidence: "merged via queue #2905 (commit 864a516, 2026-12-11); not verified live"
result: "Radament outside Normal: game.exe counts any undead in every difficulty and skips champions, uniques and superuniques outside Normal; d2d had both conditions wrong. Differential 48 of 864 rows differ before, 0 after (game.exe FUN_005f2b10 from its entry under the emulator vs d2d test through monster_update); local fork branch didle/radament-search-pr (tip 9a41ebc26) pushed to the private remote only; independent verifier not run; not verified live."
owns:
  - "docs/research/prnext4-radament-search-2026-12-11.md"
  - "docs/upstream/drafts/radament-search.md"
  - "tools/emu/rs4_*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the next provable upstream PR after #1041..#1043: Radament outside Normal (decomp63 D1, D2) had its game side run but no compiled d2d side. Done when: the differential shows mismatches before and 0 after on a local fork branch, with a draft.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace answers what game.exe does in the search and what d2d does
- [x] #2 Differential with before > 0 and after 0 on the fork branch
- [x] #3 Draft with a how-this-could-be-wrong section
<!-- AC:END -->
