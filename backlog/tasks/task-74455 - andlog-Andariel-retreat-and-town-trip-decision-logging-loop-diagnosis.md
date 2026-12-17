---
id: TASK-74455
title: 'andlog: Andariel retreat and town-trip decision logging, loop diagnosis'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T16:09:00Z'
updated_date: '2026-12-14T16:52:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 68762000
card: "andlog"
no_milestone: "overnight baseline follow-up"
branch: agent/andlog
lane: next
ship: on
evidence: "bot log lines: boss decision, town trip with trigger values"
verified: U
result: "Boss decision lines (retreat, walk-drink, chicken, escape, potion abort: boss and hero life, potions, antidotes) and town trip trigger values added, plus a diagnosis doc with four tagged proposals. Unit tests only, not verified live."
owns:
  - "internal/boss/run.go"
  - "internal/boss/encounter.go"
  - "internal/boss/decisionlog_test.go"
  - "cmd/d2bot/boss.go"
  - "internal/bot/goal.go"
  - "internal/bot/lifelog.go"
  - "internal/bot/questboard.go"
  - "internal/bot/triptrigger_test.go"
  - "docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 boss decision lines (retreat, walk-drink, chicken, escape, potion abort) log boss and hero life and potion counts
- [x] #2 town trip lines carry trigger values
- [x] #3 diagnosis doc with proposals tagged V/U
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
