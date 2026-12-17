---
id: TASK-1873
title: 'act2xp: areaxp rows for Valley of Snakes, Harem 2, Palace Cellar 1 to 3 and Duriel''s Lair'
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
card: "act2xp"
no_milestone: "from the Act 2 fidelity bot findings"
lane: next
owns:
  - "internal/levelplan/areaxp.csv"
  - "internal/levelplan/act2xp_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/levelplan/areaxp.csv has no rows for Valley of Snakes (45), Harem 2 and Palace Cellar 1 to 3 (51 to 54) and Duriel's Lair (73), so areaXPPerKill (internal/bot/recoveryxp.go:54-56) falls back to 10 x monster level, a fit that is 0.45 to 1.15 of the real means. The Claw Viper Temple route and the Amulet of the Viper quest cross lid 45. Rows come from the emulator population run (ms_spawn.py, then xp_kill_c12 and xp_kill_c16), so this card waits for night step 3 of docs/research/fidelity-open-items-2026-12-05.md. Source: act2-monster-fidelity-a-desert B2, b-dungeons B5. Build flexibility: the fix is data (a row or field in the monster table, plan data or combat profile), never a monster name or class check in Go; unknown rows return an error that names the row; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 areaxp.csv carries rows for lids 45, 51 to 54 and 73 from a game.exe population run (units, mean XP per kill at clvl 12 and 16), the run recorded in the card result
- [ ] #2 A test asserts every populated Act 2 level has a row or a documented reason (lid 73: no population)
- [ ] #3 The card result says what is verified live and what is not
<!-- AC:END -->
