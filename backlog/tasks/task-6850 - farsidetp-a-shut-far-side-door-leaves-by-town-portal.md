---
id: TASK-6850
title: 'farsidetp: a walk out blocked by a shut door of the neighbour level leaves by town portal at once'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T13:00:00Z'
updated_date: '2026-12-07T13:00:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 735160
card: "farsidetp"
no_milestone: "found on the Sorceress rerun seed 2710 (job 20261207-055605-186141-b691d8, 35 door_far_side failures)"
branch: agent/farsidetp
lane: next
verified: U
ship: on
owns:
  - "internal/bot/goal.go"
  - "internal/bot/farsidetp_test.go"
evidence: "job b691d8 bot.log 06:23:58..06:48:05 EST: hero in the Cathedral (33), goal travel to Black Marsh / Dark Wood / Stony Field routes through the Inner Cloister (32); each try walks to the border strip (100,168), lingers 12 s, nav returns ErrFarSideDoor (door is an object of the Inner Cloister, shut from this side, card navfarside); the goal travel retried 5 times per target, then the failsafe ladder (rung 1 skip target, rung 2 town reset) was the only way out; quest travel also parked tools_of_the_trade/malus."
result: "Cause: nav.ErrFarSideDoor promised 'the travel layer takes a waypoint or a town portal', but travelTo returned it as a plain leg fault; only quest/leveling travel had a town portal, and only after the same leg failed twice; goal travel had none, so it retried the 12 s linger until the failsafe ladder. Fix: travelTo (all callers) takes a town portal once on ErrFarSideDoor outside town and continues the route from town (waypoint or walk); a failed portal returns the leg fault as before. Not a blocker before (the ladder's town reset recovered), it cost about 5 tries x 13 s per target plus ladder rungs and skipped targets. Build-specific part: none. Tests: TestTravelFarSideDoorTakesTownPortal, TestTravelFarSideDoorPortalFails (Sorceress and Paladin), TestTravelOtherExitErrorNoPortal. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a hero in the Cathedral whose route home crosses the Inner Cloister door (shut, owned by the Inner Cloister) retried the walk until the failsafe ladder. Done when: travel leaves by town portal on the first door_far_side failure.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 travelTo takes one town portal on nav.ErrFarSideDoor outside town and continues from town
- [x] #2 failed portal or other exit errors keep the old leg fault path
- [x] #3 tests on two classes (Sorceress, Paladin)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
