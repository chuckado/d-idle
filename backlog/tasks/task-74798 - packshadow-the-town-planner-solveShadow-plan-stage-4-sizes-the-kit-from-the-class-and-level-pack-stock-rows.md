---
id: TASK-74798
title: 'packshadow: the town planner (solveShadow, plan stage 4) sizes the kit from the class and level pack stock rows'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T05:15:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-19
dependencies:
  - TASK-2022
priority: low
ordinal: 68946000
card: "packshadow"
branch: agent/packshadow
lane: next
verified: U
owns:
  - "internal/town/planshadow.go"
  - "internal/town/planshadow_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of potpack (TASK-2022, merged): at plan stage 4 the pickup keep comes from solveShadow which still uses the scalar knobs. Inert while town.plan stays 0, so it is not a play change tonight.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 solveShadow reads lt.PackStock(classCode, level) instead of lt.PotionBuffer / lt.PotionBufferMana (class code from the data tables, level from the player, no class literal); callers and tests in internal/town updated; with town.plan below 4 nothing changes
- [ ] #2 tests on two builds (Sorceress and Paladin) at two levels: the planned kit equals the pack stock row; town tests run with D2_MPQ_DIR and the SKIP count is stated; result says merged, not verified live and that town.plan defaults to 0 (inert today)
<!-- AC:END -->
