---
id: TASK-1733
title: 'monstand: decide the standing-Fallen knob StandOK from a live drill'
status: To Do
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
card: "monstand"
no_milestone: "from monfid1 bot findings"
lane: next
owns:
  - "internal/env/tuning_combat.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
StandOK is 0 (tuning_combat.go:76,116): a standing Fallen is dropped as never in range, while game.exe's Fallen stands until aip2=10 or until hit or rallied. Drill it and set the default. Source: docs/research/act1-monster-fidelity-2026-12-04.md section 8. Build flexibility: the fix is data (a row or field in the monster table or combat profile), never a monster name or class check in Go; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The rule is implemented from data and a unit test covers it for two builds
- [ ] #2 The card result says what is verified live and what is not
<!-- AC:END -->
