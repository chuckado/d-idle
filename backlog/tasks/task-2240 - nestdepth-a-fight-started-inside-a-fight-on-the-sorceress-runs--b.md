---
id: TASK-2240
title: 'nestdepth: a fight started inside a fight on the Sorceress runs: bound the depth'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-17 03:26'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: high
ordinal: 802240
card: "nestdepth"
no_milestone: "from the trace detector findings (docs/probes/trace-detectors-2026-12-05.md); the coordinator picks the milestone"
branch: agent/nestdepth
lane: next
verified: U
owns:
  - "internal/combat/nestguard.go"
  - "internal/combat/nestguard_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "AC2 needs a d2why -detect replay of fresh Sorceress run logs (not available offline)"
result: "Already delivered by the nestfight commits of 2026-12-05 (internal/combat/nest.go, nestguard_test.go): TestNestedFightDepthIsBounded (Paladin and Sorceress) shows at most one nested fight (depth 2 total, deliberate, V arena rows), a third level and any fight inside a retreat walk refused and counted; passes on the worker host. No code change here. AC2 (d2why -detect replay reports 0 nesting episodes) NOT verified: needs fresh Sorceress run logs, not live-verified; the card stays open for that replay."
evidence: "go test -p 1 -run TestNestedFightDepthIsBounded|TestRetreatWalkDoesNotNestAFight ./internal/combat (Paladin and Sorceress); wiring: internal/combat/fight.go:208 enterFight, nest.go:30-45 nestedFight/refuseNested; commits ad3529785, 0b77bf498"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: d2why -detect over 26 Sorceress runs of 2026-12-04 and 05 finds 23 nesting episodes up to 90 fights deep and fight records of 263 to 501 s with 0 attacks (crowd of 20 to 40, nav stuck, yielding, a new fight); the Neo Paladin shows the same four times. Done when: a fight started from a yield hand-over while a fight is open on the same hero is refused (depth 1), and the replay of the real excerpt (internal/tracedetect/testdata/real-sorc.log shape) shows no nesting. Coordinate with TASK-1891 to 1894 (neoincident); do not duplicate their files.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A depth guard test with a wall and 20 monsters: no fight nested deeper than one
- [ ] #2 d2why -detect over a replayed run reports 0 nesting episodes
<!-- AC:END -->
