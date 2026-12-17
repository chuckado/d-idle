---
id: TASK-1734
title: 'monkite: kite and step-back rules assume monsters that can be out-walked'
status: To Do
assignee:
  - pro-runner
created_date: '2026-12-04T19:40:00Z'
updated_date: '2026-12-04T19:40:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 738000
card: "monkite"
no_milestone: "from monfid1 bot findings"
lane: next
owns:
  - "internal/env/tuning_combat.go"
  - "internal/combat/fight.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
KiteDistance 10, KiteRetreat 12 and the step back (fight.go:628) ignore that Zombie, Brute and Corrupt Rogue run with a pace and a fleeing Fallen runs at pace 50; d2d monsters now walk at 75 percent. Make the kite per-class data (run/pace) and re-tune. Source: docs/research/act1-monster-fidelity-2026-12-04.md section 8. Build flexibility: the fix is data (a row or field in the monster table or combat profile), never a monster name or class check in Go; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The rule is implemented from data and a unit test covers it for two builds
- [ ] #2 The card result says what is verified live and what is not
<!-- AC:END -->
