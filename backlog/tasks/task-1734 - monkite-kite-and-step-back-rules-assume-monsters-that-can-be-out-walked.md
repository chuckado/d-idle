---
id: TASK-1734
title: 'monkite: kite and step-back rules assume monsters that can be out-walked'
status: In Progress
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
branch: agent/monkite
owns:
  - "internal/env/tuning_combat.go"
  - "internal/combat/fight.go"
exclusive: []
contracts: []
result: "merged, not verified live. Kite, step back and curse retreat were already data-driven (RunnerGuard knob, monstats Run column, botthreat); this adds the same guard to the melee back-off (meleeGuard), which still walked away from runners. Ships ON under the existing RunnerGuard (default 1). Fleeing Fallen pace 50 is a runtime state, not table data: not covered. Earned signal: kite and back-off steps vs deaths to Zombie/Brute/Rogue packs."
evidence: "go test -p 1 ./internal/combat ./internal/env; TestMeleeGuardHoldsAgainstRunners (Paladin default and Blizzard)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
KiteDistance 10, KiteRetreat 12 and the step back (fight.go:628) ignore that Zombie, Brute and Corrupt Rogue run with a pace and a fleeing Fallen runs at pace 50; d2d monsters now walk at 75 percent. Make the kite per-class data (run/pace) and re-tune. Source: docs/research/act1-monster-fidelity-2026-12-04.md section 8. Build flexibility: the fix is data (a row or field in the monster table or combat profile), never a monster name or class check in Go; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The rule is implemented from data and a unit test covers it for two builds
- [x] #2 The card result says what is verified live and what is not
<!-- AC:END -->
