---
id: TASK-74319
title: 'pinwire: call pinFight from the fight loop'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T15:44:00Z'
labels:
  - bot
  - bot-fix
milestone: m-21
dependencies: []
priority: medium
ordinal: 68721000
card: "pinwire"
branch: agent/land019-p9
lane: next
ship: on
result: pinFight now runs after castFirst in the fight loop (ship on, no knob, config hash unchanged); unit-tested only, not live
evidence: "grep \"pinfight\" in the combat decision log (wedged: swinging in place)"
verified: U
owns:
  - "internal/combat/fight.go"
  - "internal/combat/pinfight_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-13 22:35'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pinFight called after castFirst in the fight loop
- [x] #2 test fails without the call (Sorceress and Paladin)
<!-- AC:END -->
