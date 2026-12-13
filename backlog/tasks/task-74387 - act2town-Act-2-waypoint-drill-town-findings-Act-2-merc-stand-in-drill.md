---
id: TASK-74387
title: 'act2town: Act 2 waypoint drill, town findings, Act 2 merc stand-in drill'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T19:32:00Z'
labels:
  - bot
  - drill
  - T2
dependencies: []
priority: medium
ordinal: 68741000
card: "act2town"
no_milestone: "owner fan-out 2026-12-13, matrix rows 3 4"
branch: agent/act2-town
lane: next
verified: U
result: "Lab engine (tyraeldoor-line20261209-29e0d578, the worker host), CHEATED setup, writes after start 0, NOT live in the real game: drill.act2.waypoints.oasis GREEN Paladin and Sorceress seed 11 (wp 40 -> 43); Arcane 74 and Canyon 46 rows not buildable (the driver chunks never use those waypoints, see probe doc); drill.act2.merc.standin GREEN both classes; drill.act2.town GREEN Paladin, Sorceress RED once (nav pocket in Lut Gholein) then GREEN; drill.act2.cube Sorceress RED twice, the bot asks waypoint 74 for target 60 (bug candidate, not fixed, outside owns). No class-specific data: rows run for both classes."
controls: TODO
owns:
  - "tools/provingground/scenarios/act2waypoints.json"
  - "tools/provingground/scenarios/act2merc.json"
  - "docs/probes/act2-town-waypoints-2026-12-13.md"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 drill.act2.waypoints run on Paladin and Sorceress seed 11
- [x] #2 Act 2 merc stand-in drill run or its blocker recorded
- [x] #3 findings recorded in the probe doc
<!-- AC:END -->
