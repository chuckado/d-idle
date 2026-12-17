---
id: TASK-2241
title: 'pinfight: pinned fights with 0 attacks: fight in place when wedged'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: high
ordinal: 802241
card: "pinfight"
no_milestone: "from the trace detector findings (docs/probes/trace-detectors-2026-12-05.md); the coordinator picks the milestone"
branch: agent/pinfight
lane: next
verified: U
partial: true
partial_reason: "helper only; wiring into fight.go is outside owns"
result: "pinFight helper + unit tests (swing within 5 s when wedged by 8 monsters, no mana, idle window, contact) in pinfight.go, offline only. NOT wired: the call belongs after castFirst in fight.go (not in owns); follow-up card needs fight.go. AC1 test is at helper level; AC2 not run."
owns:
  - "internal/combat/pinfight.go"
  - "internal/combat/pinfight_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: 49 fight records with 0 attacks and hostiles near, 6377 s in all, in 26 Sorceress runs (detector pinned); the walk step away does not move the hero. Done when: a hero with 0 attacks for 5 s and hostiles adjacent attacks in place at once (card 2046 progresswatch carries the ladder; this card is the fight side).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Test: wedged by eight monsters swings within 5 s
- [ ] #2 d2why -detect pinned count falls on a replayed run
<!-- AC:END -->
