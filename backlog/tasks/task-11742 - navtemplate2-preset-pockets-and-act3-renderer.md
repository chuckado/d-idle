---
id: TASK-11742
title: 'navtemplate2: presets 120/121 pockets explained, Act 3 renderer agreement'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-07T21:30:00Z'
updated_date: '2026-12-07T22:21:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies:
  - TASK-11300
priority: medium
ordinal: 734300
card: "navtemplate2"
no_milestone: "follow-up of navtemplate (TASK-11300)"
branch: agent/navtemplate2
lane: next
verified: U
owns:
  - "cmd/navtemplate/"
  - "docs/nav-template-coverage.md"
  - "data/navtemplate/"
evidence: "navtemplate run on the 1.14d MPQs with the fork drlg-dump (same options as TASK-11300: 20/2/10/10 seeds), exit 0 against the old baseline; drlg-dump of levels 26, 33, 102, 120, 121, 124, 131 for the level sizes; go vet/test ./cmd/navtemplate"
result: "Presets 120/121: a grid bug, not a missing mechanic; a lone floor in the DS1 corner tile outside the level looked like an edge exit, and both levels link only by warp. Warp-only levels (Levels.txt Vis all with a Warp) now walk warps only: 120, 121, the Kurast temples, Catacombs 4 and Durance 3 pass; no transition row added. Act 3: the renderer read DT1 candidates in file order without the three files the game appends (Blank, InvisWal, Warp), so hidden style 49 marker walls took a blocking fallback tile; fixed, Act 3 agreement 99.72 % -> 100.00 % (0/0 disagreements), Act 1 99.99, Act 2 99.99, Act 4 100.00, Act 5 100.00. Maze template and pair outcomes unchanged; failing.json regenerated (11 ids fewer). Offline only, not verified live; nothing build-specific."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the navtemplate proof left two open correctness questions. Presets 120 (Arreat Summit) and 121 (Nihlathak's Temple) failed with their warps in a pocket no edge opening reaches and no transition row explained it; Act 3's renderer agreement with drlg-dump was 99.72 % (10,667 subtiles the renderer blocked and the generator left open) against 99.98 %+ elsewhere. Done when: the 120/121 cause is classified (missing game mechanic with transition rows, or a grid bug fixed), the Act 3 cause is classified and fixed in the grid builder with the new per-act agreement in docs/nav-template-coverage.md, and data/navtemplate/failing.json is regenerated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Presets 120 and 121: cause found with drlg-dump and the DS1 contents; transition rows added if a game mechanic joins them, else the grid builder fixed
- [x] #2 Act 3 renderer disagreement classified and fixed in cmd/navtemplate; agreement per act reported in docs/nav-template-coverage.md
- [x] #3 data/navtemplate/failing.json regenerated (ids only) and navtemplate check passes against it
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
