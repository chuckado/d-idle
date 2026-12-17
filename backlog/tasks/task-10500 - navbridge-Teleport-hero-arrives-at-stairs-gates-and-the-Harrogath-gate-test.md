---
id: TASK-10500
title: >-
  navbridge: Teleport hero arrives at stairs gates (no more "already there:
  empty path"), Harrogath gate proof
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T20:30:00Z'
updated_date: '2026-12-07T21:01:00Z'
labels:
  - bot
  - bot-fix
  - unverified-live
  - lane-bot
dependencies: []
priority: high
ordinal: 734300
card: "navbridge"
no_milestone: "two executor findings of navact25 (#2391)"
branch: agent/navbridge2
lane: next
verified: U
ship: on
owns:
  - "internal/nav/transition.go"
  - "internal/nav/transition_acts_test.go"
  - "internal/nav/corpus_test.go"
  - "docs/nav-transitions.md"
evidence: "go test -p 1 ./internal/nav -run 'TestCrossBridgeStairsBothHeroes|TestCrossHarrogathGateOpensByUse|TestCrossActs25' (offline, fixture seeds 204, 207, 246)"
result: "Cross compared the gate distance with the position the attempt STARTED from, so after a Teleport hop (walk to the gate is empty, ErrAlreadyThere) it dropped the push and ended 'already there: empty path'; it now reads the position after the walk (class-agnostic, no new data field). 50 to 51, 51 to 52, 52 to 53 and 107 to 106 arrive for the Sorceress, the Paladin unchanged. Harrogath gate 109 to 110: the cut_off was the recorded-map loader not modelling the gate object (class 449), not the executor or a quest gate; with it modelled both heroes open it by use. Whether the real game needs a quest state for the gate is U. Kurast pocket rows (80 to 95, 81 to 97, 82 to 99) have no map in the fixture seeds: not run. NOT verified live. Build-specific: none."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the navact25 tables showed a Teleport hero failing at stairs and both heroes failing at the Harrogath gate. Done when: both are explained, the stairs fixed and tested for both builds, and the gate has a test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Teleport hero crosses the stairs rows on the fixture seeds, Paladin still does
- [x] #2 Harrogath gate decided and covered by a test
- [ ] #3 Live smoke (coordinator)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
