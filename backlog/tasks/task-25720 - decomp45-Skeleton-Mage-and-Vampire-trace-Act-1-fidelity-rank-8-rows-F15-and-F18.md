---
id: TASK-25720
title: 'decomp45: Skeleton Mage and Vampire trace (Act 1 fidelity rank 8, rows F15 and F18)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-09T05:08:00Z'
labels:
  - d2d
  - research
dependencies: []
priority: medium
ordinal: 25611000
card: "decomp45"
no_milestone: "follows the Act 1 fidelity audit rank 8"
branch: agent/decomp45
lane: next
verified: U
result: "Skeleton Mage and Vampire: think 0 of 3,000 each (fresh seed), Skeleton Mage owner El pair 81 of 81 equal (V run); vampire5 aip5 1 so it never casts Firewall or Meteor (D, V run); raises nothing (V run). No d2d deviation on Normal Act 1, no PR candidate; bot findings B1 to B4 (danger table dps 0 for skeleton mages, vampire2-9 missing from unblockable.json). Not verified live; shot flight and launch frame U."
owns:
  - "docs/research/decomp45-skmage-vampire-trace.md"
  - "tools/emu/sv45_run.sh"
  - "tools/emu/sv45_acts.py"
  - "tools/emu/sv45_el.py"
  - "tools/emu/sv45_el_run.sh"
  - "tools/emu/sv45_el_d2d.cpp"
  - "tools/emu/sv45_build.sh"
exclusive: []
contracts: []
evidence: "docs/research/decomp45-skmage-vampire-trace.md on origin/main"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Decompose game.exe vs d2d vs our bot for F15 Skeleton Mage and F18 Vampire (docs/research/act1-monster-fidelity-2026-12-04.md section 5 rank 8). Docs and emulator only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace doc with Q1.., D1.., B1.., recipe and matrix text
- [x] #2 Fresh game.exe differential for the think replay and the owner's El pair
<!-- AC:END -->
