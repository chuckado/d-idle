---
id: TASK-1136
title: 'missilekind: combat.missileDodge writes no evidence line against Gloam bolts although missiles are listed'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-28T10:56:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-17
dependencies: []
priority: low
ordinal: 539000
card: "missilekind"
lane: later
owns:
  - "internal/combat/"
  - "internal/d2/"
  - "tools/provingground/scenarios/evidence.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Lab 2026-11-28 (docs/probes/lab-night-results-2026-11-28c.md): evid.missile-dodge RED on both classes on main 88afb1633 and again with the played hero on cf50b482e (no death then, 73 and 66 kills): 0 combat evidence rule=missileDodge lines and 0 sidestepping missile lines, while the journal shows non-empty debug missiles replies (6 of 2532 reads, then 15 of 3037). The scenario note calls exactly this the finding: the kind match (firewall, hydra, chaos, lightning in the name) does not hold for willowisp1. U: the name of the bolt, and whether the few listed rows were hit effects (speed 0). Done when the three criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The missiles.txt name and id of the Gloam bolt as the lab d2d lists it are recorded (debug missiles reply of one evid.missile-dodge run), tagged V
- [ ] #2 Either d2.MissileKindByName classes that missile as dangerous with a test for it and one other monster missile, or the scenario spawns a monster whose missile is in the table and the note says why the Gloam bolt is left out
- [ ] #3 evid.missile-dodge GREEN on Paladin and Sorceress on the lab, outcomes counted
<!-- AC:END -->
