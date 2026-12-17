---
id: TASK-1877
title: 'mercboss: Merc gates count a living merc as one flat level, game.exe halves its damage on boss rows'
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
priority: low
ordinal: 739000
card: "mercboss"
no_milestone: "from the Act 2 fidelity bot findings"
lane: next
owns:
  - "internal/merc/policy.go"
  - "internal/plandata/boss_levels.go"
  - "internal/merc/mercboss_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/plandata/boss_levels.go:11-24 and the merc gates (internal/merc/policy.go MercAliveGate, FloorMerc) count a living merc as a flat one-level help. FUN_0057c060 scales a hireling's damage on a row with the MonStats boss flag by DifficultyLevels HireableBossDamagePercent (50 / 35 / 25), so on Radament, The Summoner, Duriel and Andariel in Normal the merc is worth about half. d2d has the rule; the emulator oracles stub it out (matrix ME07), so the value is read, not run. Wait for the D13 differential (night plan step 7) before changing the level offset. Source: act2-monster-fidelity-d-bosses B3. Build flexibility: the fix is data (a row or field in the monster table, plan data or combat profile), never a monster name or class check in Go; unknown rows return an error that names the row; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The merc help on a boss row is scaled by the difficulty percent read from DifficultyLevels data, not a literal
- [ ] #2 Unit test: the same kit passes the gate on a plain pack and the boss gate moves by the scaled amount, for two builds
- [ ] #3 The card result cites the D13 differential count, or says it was not run
<!-- AC:END -->
