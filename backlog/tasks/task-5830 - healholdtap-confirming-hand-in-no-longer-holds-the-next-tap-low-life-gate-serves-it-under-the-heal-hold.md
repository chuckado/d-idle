---
id: TASK-5830
title: 'healholdtap: a confirming hand-in no longer holds the next tap; the low life gate serves it under the heal hold'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T06:45:00Z'
updated_date: '2026-12-07T06:45:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 5830000
card: "healholdtap"
no_milestone: "follows handintap"
branch: agent/healholdtap
lane: next
verified: U
owns:
  - "internal/scenario/taps.go"
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "internal/bot/goal.go"
  - "internal/bot/healholdtap_test.go"
evidence: "go vet internal/bot, internal/scenario, cmd/d2scenario and go test -p 1 of the three packages ok on the worker host at nice 19"
result: "Arm A stalled at the Cain report (jobs 20261206-235208-415bd-0c750d, 20261207-001529-87ea4-d7b582) on two locks: the tapper counted the read hand-in's final 'confirming' view as in flight, so with the report running it never tapped Hand in; and the bot's low life gate looped heal trips at life 64% while Akara's heal was held for the player's reward, so a tap would not have been served either. HandInInFlight is now 'running' only; the gate serves a queued Hand in under the heal hold. Class-agnostic, tests on Sorceress and Paladin. Offline only, not verified live (verification run of arm A seed 2600 handed to the coordinator)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: arm A (default Paladin) stalled 30 virtual minutes at search_for_cain/report after #2339. Done when: the tapper taps Hand in after a confirming hand-in and the low life gate in town serves the tap when the healer holds the player's reward.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 HandInInFlight counts only running; tapper and tap engine tests cover confirming and the incident view
- [x] #2 lowLifeGate serves a queued hand-in when the heal is held, tested on two classes
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
