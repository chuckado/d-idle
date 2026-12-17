---
id: TASK-6610
title: 'gatedoorlog: a gate door walk cut by a fight is no reach failure'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T12:05:00Z'
updated_date: '2026-12-07T12:30:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 6610000
card: "gatedoorlog"
no_milestone: "follow-up of monkgatenav from the Sorceress seed 2710 rerun"
branch: agent/gatedoorlog
lane: next
ship: on
verified: U
owns:
  - "internal/nav/gatedoor.go"
  - "internal/nav/monkgate_test.go"
evidence: "go test -p 1 -run 'MonasteryGate|GateDoorWalk' ./internal/nav ok; the new test fails on main (logs 'could not reach the gate door' err=context canceled)"
result: "Offline only, not verified live. Sorceress seed 2710 (job 20261207-055605-186141-b691d8, tip 5076a67cf) crossed Monastery Gate to Outer Cloister 11 of 11 times: monkgatenav works for her too. Its 21 'could not reach the gate door' lines were in Outer Cloister, Barracks and Catacombs, 19 with err 'context canceled' (a fight or crowd-retreat preempted the walk) and 2 'left the game to survive'; its one grid dump was drawn on the town level. useDoorAt now logs 'nav: gate door walk interrupted' when the context is done, the observation fails or the level changed, and keeps the once-per-game grid for a real reach failure. Behaviour unchanged (still returns true, retries bounded as before). Class-agnostic, no build data."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Sorceress rerun of seed 2710 looked like the Monastery Gate door bug was still open (21 "could not reach the gate door" lines), but every line was a walk cancelled by combat or a survival exit in later levels, and the diagnostic grid was spent on the town. Done when: an interrupted door walk logs as interrupted, not as a reach failure, and the grid stays for a real one, tested on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 useDoorAt logs 'gate door walk interrupted' for a cancelled walk or a level change, without the grid dump
- [x] #2 TestGateDoorWalkCancelledByAFightIsNoReachFailure (Paladin and Sorceress) passes and fails without the fix
- [x] #3 go vet and go test of internal/nav and internal/bot pass
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
