---
id: TASK-2022
title: 'potpack: class and level rows for the pack potion stock (healing and mana)'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 2022000
card: "potpack"
branch: agent/potpack
lane: later
evidence: docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md
verified: U
owns:
  - "internal/env/tuning_loot.go"
  - "docs/probes/potpack-2026-12.md"
exclusive: []
contracts: []
updated_date: '2026-12-17 04:21'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay carries 4 to 8 healing and 4 to 10 mana potions in the pack at level 1 to 12 (BuildFiles/*/*StartBuild.js); ours is 4 and 2 for every class. Done when: per class and level stock rows exist as data and a staged run shows the effect on mana trips and on the Paladin heal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 rows as data, not a formula in Go; table test for two builds at three levels
- [ ] #2 staged tier run before and after, mana trips counted; pack cell budget checked against loot.freeCellsKeep
<!-- AC:END -->
