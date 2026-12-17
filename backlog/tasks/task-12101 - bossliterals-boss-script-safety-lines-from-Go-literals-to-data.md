---
id: TASK-12101
title: 'bossliterals: boss script safety lines move from Go literals to data'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T22:30:00Z'
updated_date: '2026-12-07T22:30:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 735300
card: "bossliterals"
no_milestone: "ADR 0035 chain, card 2 of 2 approved 2026-12-07"
branch: agent/bossliterals
lane: next
verified: U
owns:
  - "internal/boss/act1.go"
  - "internal/boss/act2.go"
  - "internal/boss/act3.go"
  - "internal/boss/act4.go"
  - "internal/boss/act5.go"
  - "internal/boss/farm_scripts.go"
  - "internal/boss/waves.go"
  - "internal/boss/lines.go"
  - "internal/boss/lines_test.go"
  - "internal/boss/scriptlines.json"
evidence: "go vet ./internal/boss ./cmd/d2bot; go test -p 1 ./internal/boss (offline)"
result: "The 22 boss scripts no longer carry EscapePct, ChickenPct, DrinkPct, RetreatPct, MaxRetreats, MinPotions or RouteMinLifePct as Go literals: they come from internal/boss/scriptlines.json (rows keyed by Script.Name, today's values, unchanged) through withLines; the wave loop defaults 50 and 12 come from Baal's row. Tests: every script's resolved lines equal the old literals (golden dump), unknown script name is an error, Andariel encounter rows for Paladin and Sorceress unchanged, and a guard test fails on any such literal in internal/boss or cmd/d2bot/boss*.go. No hardcore values. Not moved (not in the listed set): hazard parameters (NoPotionLowLife, CrowdedAndHurt, ColdAura) and OuterClear MinLifePct in the scripts; the class rows of encounters.json were already data. Offline only, not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ADR 0035 and build flexibility: safety lines are data rows, not literals. Done when: no boss script holds such a number in Go, values unchanged, tests prove it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Script safety lines in scriptlines.json, values equal the old literals (golden test)
- [x] #2 Guard test fails on a re-introduced literal
- [x] #3 No behaviour change, no hardcore values
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
