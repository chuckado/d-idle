---
id: TASK-2241
title: 'pinfight: pinned fights with 0 attacks: fight in place when wedged'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-17 03:16'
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
partial_reason: "AC2 needs a lab replay of a run with the pinned detector (d2why -detect)"
result: "merged, not verified live. pinFight helper (pinfight.go) is wired into the fight loop in fight.go by card pinwire (commit dbffdc9a0); unit tests incl. TestPinFightWiredIntoClear on Sorceress and Paladin pass offline. AC2 (d2why -detect pinned count on a replayed run) not run: needs a lab replay."
evidence: "go vet ./internal/combat; go test -count=1 -p 1 -run PinFight ./internal/combat ok on origin/main 9f3ed6eb6"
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
- [x] #1 Test: wedged by eight monsters swings within 5 s
- [ ] #2 d2why -detect pinned count falls on a replayed run
<!-- AC:END -->
