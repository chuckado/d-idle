---
id: TASK-12560
title: 'judgeminion: official and bossarena judges accept any death of the boss as our kill'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T16:30:00Z'
updated_date: '2026-12-07T16:45:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-lab
dependencies: []
priority: medium
ordinal: 735000
card: "judgeminion"
no_milestone: "owner decision 2026-12-07"
branch: agent/judgeminion
lane: next
verified: U
owns:
  - "internal/scenario/official.go"
  - "internal/scenario/official_test.go"
  - "cmd/d2scenario/official.go"
  - "cmd/d2scenario/official_test.go"
  - "cmd/d2scenario/bossarena.go"
evidence: "go vet and go test -p 1 ./internal/scenario ./cmd/d2scenario ok on the worker host (offline, no live run)"
result: "Decision line: 'In a solo game any death of the target monster counts as our kill (hero, minions, merc, other): owner 2026-12-07'. scenario.IsBossDeathLine accepts the combat kill or killtime line of the boss (any killer, no class literals); used by BossDecision, the official kill-stop (killStop.Feed) and the bossarena attempt reader. boss_killed assert already took killtime (necrosolid). Wrong boss, no kill stay RED; void conditions, no_writes, deaths policy and the 8 of 10 gates unchanged. Table tests (a)-(g) for Sorceress, Paladin, Necromancer. NOT done: journal kill counters (internal/journal/reduce.go counts combat kill only; adding killtime would double count). Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a Necromancer whose minions kill Andariel read RED. Done when: any death of the target counts in a solo game.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 judges accept killtime or combat kill of the boss, any killer
- [x] #2 table tests for hero, minion, none, other boss, after death, merc, DoT
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
