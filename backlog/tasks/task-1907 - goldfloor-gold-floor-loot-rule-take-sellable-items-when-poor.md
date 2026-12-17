---
id: TASK-1907
title: 'goldfloor: gold floor loot rule: take sellable items when poor (SoloLeveling idea)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 766000
card: "goldfloor"
no_milestone: "follows sololeveling research"
branch: agent/goldfloor
lane: later
verified: U
result: ""
owns:
  - "internal/loot/goldfloor.go"
  - "internal/loot/goldfloor_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: below a per difficulty gold floor SoloLeveling also picks up sellable items worth at least a price per inventory cell and sells them in town (PickitOverrides.js lines 103-111, TownOverrides.js lines 1040-1052). Our poor early hero puts most gold into potions (XPGAP, knobs town.tpMinGold). Done when: a pure judge rule with the floor as data and a pack pressure guard exists. Ship ON to the canary per the fast lane unless the card review says dark.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 same item judged differently below and above the floor
- [ ] #2 pack pressure case keeps room for potions
- [ ] #3 floor per difficulty from data
<!-- AC:END -->
