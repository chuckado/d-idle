---
id: TASK-74611
title: >-
  deathlog: per-death autopsy log (life curve, damage source, potion state in
  the last 10 game seconds)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T16:15:00Z'
updated_date: '2026-12-16T17:02:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: high
ordinal: 68862000
card: "deathlog"
branch: agent/deathlog
lane: next
verified: U
owns:
  - "internal/bot/observe.go"
  - "internal/bot/autopsy.go"
  - "internal/bot/autopsy_test.go"
exclusive: []
result: "merged, not verified live"
evidence: "owns widened to autopsy.go and autopsy_test.go (Autopsy fields, helper, test); go vet + go test -p 1 -run Autopsy|Death ./internal/bot ok; TestAutopsyLifeBeforeDeath on Sorceress and Paladin"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Source: docs/probes/earned-andariel-treatment-2026-12-16.md. Goal: Act 1 reads 8 of 10 earned Andariel kills per class on the shipping engine (decisions.md 2026-12-14 order of work). 21 to 35 of 30 to 47 deaths per run happen with 3 or more potions in the kit and last action drink-life; nobody can say why the hero is at 28 to 44 percent life before it engages Andariel or what outdamages the potions. The treatment doc lists this as not logged. This is the measurement that decides the potion policy card, so no potion policy change before this data exists (an Act 2 detour is impossible: Act 2 opens after Andariel dies).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 each 'character died' autopsy line carries life percent at -10 s, -5 s, -1 s, the last damage source if known, potions drunk and the belt state
- [x] #2 test on two builds; no behaviour change; result says merged, not verified live
<!-- AC:END -->
