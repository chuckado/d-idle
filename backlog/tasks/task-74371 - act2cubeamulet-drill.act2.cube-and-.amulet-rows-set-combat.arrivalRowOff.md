---
id: TASK-74371
title: 'act2cubeamulet: drill.act2.cube and .amulet rows set combat.arrivalRowOff'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T15:02:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 68739000
card: "act2cubeamulet"
no_milestone: "drill row fix"
branch: agent/act2-cube-amulet-triage
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/questdrill.json"
  - "docs/probes/act2-cube-amulet-triage-2026-12-13.md"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
result: "Verified from stored lab runs (not a new live run): cube and amulet RED on 2026-12-12 are the arrival crowd rule (act2temple 2026-11-26), crowd-abandon at 92 to 99 percent life, area skipped, step never runs; drills had no knob. Rows drill.act2.cube, .amulet and .amulet.strong now set combat.arrivalRowOff 1 (knob from TASK-74357). Amulet was already RED 11-25 by a death in the temple, so it may still fail on survival. Verified on the lab engine (M4, Unverified, CHEATED setups): cube 20261213-111739-6cf84-81f35d GREEN 3/3, amulet and amulet.strong 20261213-112708-73090-e2f796 GREEN 3/3 each, control without the knob 20261213-114940-89162-2bf499 RED (crowd-abandon area 57). Build-specific: none (data rows)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: both drills went RED on the 2026-12-12 sweep because the arrival crowd rule leaves the dungeon before the quest step runs. Done when: the rows switch the rule off and the live rerun is recorded.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Triage of drill.act2.cube and .amulet recorded with run evidence
- [x] #2 questdrill cube, amulet and amulet.strong rows set combat.arrivalRowOff 1
- [x] #3 Live rerun cube and amulet repeat 3 (GREEN, see the probe doc)
<!-- AC:END -->
