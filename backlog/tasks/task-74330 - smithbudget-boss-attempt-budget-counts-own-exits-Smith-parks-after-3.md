---
id: TASK-74330
title: 'smithbudget: boss attempt budget counts own exits, Smith parks after 3'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T17:06:00Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A boss chunk whose runs end by the hero's own exit parks after ownExitBudget counted runs
- [ ] #2 Budget is encounter data (Smith 3), a travel hop cannot reset it
- [ ] #3 Tests for Paladin and Sorceress, vet and go test clean
<!-- AC:END -->
