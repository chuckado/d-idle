---
id: TASK-1874
title: 'elsidedmg: Incoming damage model and watches ignore El side parts, mana drain and stamina drain'
status: To Do
assignee:
  - pro-runner
created_date: '2026-12-05T13:00:00Z'
updated_date: '2026-12-05T13:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 739000
card: "elsidedmg"
no_milestone: "from the Act 2 fidelity bot findings"
lane: next
branch: agent/land019-p10
result: "ElSideRows/ElSideLoss (resource/sim.go) read the El rows as game.exe applies them (slots 2,3 take El1 numbers, chance 0 never rolls, unknown type errors naming the row; el-slot-numbers-2026-12-11 V run) and ElSideHit (safety.go) applies the hero resists; manaBurnClose and the flee points also fire for a mana El row (Target.drainsMana). Sim Scenario takes El rows. Tests: poison, lightning, mana, Sorceress/Barbarian/Necromancer. Offline, not live. NOT wired into combat/danger.go HitDamage (not in owns); stamina drain is modelled as no pool loss. Behaviour change: held, not queued."
owns:
  - "internal/resource/sim.go"
  - "internal/combat/safety.go"
  - "internal/combat/hard.go"
  - "internal/combat/elside_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The incoming damage model (internal/resource/sim.go, internal/combat/safety.go) reads no El side part: poison from Plague Bearer, Embalmed and Guardian, lightning from Claw Viper and Scarabs, fire from Salamander and Sand Raider Fire Hit, stamina drain from Itchies and Black Locusts. The mana burn watch (internal/combat/hard.go:40,63 manaBurnClose) reads only the unique mod AffixManaBurn, so a plain Specter or Apparition drain is not watched. d2d drops the mana and stamina drains today (matrix MA18), so this matters on the original game and after the fork fix; wait for the emulator differential of MA19 and MA18 before choosing numbers. Source: act2-monster-fidelity-a-desert B3, b-dungeons B4, c-late B1. Build flexibility: the fix is data (a row or field in the monster table, plan data or combat profile), never a monster name or class check in Go; unknown rows return an error that names the row; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The damage model takes the El rows of the monster table (type, chance, min, max, length) as data and a unit test covers a poison row and a lightning row
- [x] #2 The mana burn watch also fires for a monster row whose El type is mana, not only for the unique mod
- [x] #3 Tests run for the default Sorceress and one other build; numbers come from the differential result, cited in the card result
<!-- AC:END -->
