---
id: TASK-2025
title: 'evademask: a protected section for retreat walks: upkeep, gold interlude, pickup and yield off'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies:
  - TASK-1891
priority: medium
ordinal: 2025000
card: "evademask"
branch: agent/evademask
lane: later
evidence: docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md
verified: U
owns:
  - "internal/combat/evademask.go"
  - "internal/combat/evademask_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay switches off precast, pickup and the town worker around every evasive move and passes allowClearing false (Core/SoloEvents.js:522-580); our retreat walk can be interrupted by any of them. Done when: a mover that calls every hook sees zero interrupts for two classes. Depends on card 1891 (nestfight) of the Neo incident.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 test: mover whose GoTo calls every hook, count interrupts, Paladin and Sorceress
- [ ] #2 no change to the safety decision order
<!-- AC:END -->
