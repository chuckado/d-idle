---
id: TASK-74330
title: 'smithbudget: boss attempt budget counts own exits, Smith parks after 3'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T17:06:00Z'
updated_date: '2026-12-15T21:20:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 68723000
card: "smithbudget"
no_milestone: "held branch, owner decides"
branch: agent/smithbudget
lane: next
verified: U
evidence: "merged via queue #3124 (commit feb9ba4, 2026-12-12); not verified live"
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/bot/task.go"
  - "internal/bot/questboard.go"
  - "internal/bot/runner.go"
  - "internal/bot/smithbudget_test.go"
  - "internal/questboard/exec.go"
  - "internal/questboard/exec_test.go"
exclusive: []
contracts: []
result: "Smaller variant chosen over reusing brAttempt: brAttempt is tied to the Blood Raven gate (kit, gold, clvl wait), a count in KillBoss plus a park code on the board is class-free. Boss.Encounter.ownExitBudget (Smith row, disabled stub, 3; Blood Raven keeps knob brAttempts) counts town portal, chicken and trip exits; the spending run makes the board adapter report StepFailed code own_exit_budget, which parks the chunk as gave_up at once, so a travel_barracks StepRan cannot reset it. Offline only: vet and tests of boss, bot, questboard pass on the worker host; effcfg hash bfaf8094fdc6 before and after; the Smith row is a disabled stub and the lookup (boss.Encounters, by boss name, no enabled check) still reads it: the test passes the plan name 'The Smith' through KillBoss and sees budget 3; new tests compile on origin/main and FAIL at runtime there (scratch worktree: '--- FAIL: TestKillBossCountsOwnExits: third own exit not counted against budget 3', '--- FAIL: TestOwnExitBudgetParksAtOnce/Paladin and /Sorceress: not parked'); seed 2800/3800 exit counts UNVERIFIED, no live run."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A boss chunk whose runs end by the hero's own exit parks after ownExitBudget counted runs
- [x] #2 Budget is encounter data (Smith 3), a travel hop cannot reset it
- [x] #3 Tests for Paladin and Sorceress, vet and go test clean
<!-- AC:END -->
