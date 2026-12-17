---
id: TASK-10710
title: 'navwphop: waypoint hop when the way back to a level without waypoint has no portal'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T20:10:00Z'
updated_date: '2026-12-07T20:10:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 735000
card: "navwphop"
no_milestone: "follows slice A/B 2026-12-07"
branch: agent/navvoid9905
lane: next
verified: U
owns:
  - "internal/nav/exit.go"
  - "internal/nav/wphop_test.go"
  - "internal/town/noportal_test.go"
evidence: "go vet + go test -p 1 ./internal/nav ./internal/town ok (worker host, nice 19). Cause read from the A/B bot logs (seed 9740 arm A: Save and Exit chicken, 'back to field: no portal in the unit table', 26 s of on-foot walk 1 -> 27, 'no route from level 27 to 37')."
result: "nav.ToArea takes the waypoint of the route level nearest to a target that has no waypoint (Catacombs 2 for level 37), next nearer on failure (cap 2), then walks the rest; before it walked the whole chain from the town and died on a guessed edge. Offline tests: nav hop sim (hop, untouched waypoint falls back, neighbour is walked) and town BackToField without portal for Paladin and Sorceress. NOT verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: after a chicken by Save and Exit the town portal is gone; BackToField had no waypoint for level 37 (none) and walked the chain on foot. Done when: ToArea hops over the nearest route waypoint and the offline tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ToArea hops via the nearest waypoint on the route for a level without waypoint, falls back to the walk
- [x] #2 offline tests for the hop and for BackToField without a portal (Paladin and Sorceress)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
