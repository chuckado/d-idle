---
id: TASK-8140
title: 'sorcaheadhold: a skill point ahead of the table waits for the next row instead of buying a later row'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T16:45:00Z'
updated_date: '2026-12-07T16:45:00Z'
labels:
  - bot
  - bot-fix
  - unverified-live
  - lane-bot
dependencies: []
priority: high
ordinal: 734000
card: "sorcaheadhold"
no_milestone: "earned Sorceress at Andariel diagnosis"
branch: agent/sorcandy
lane: next
verified: U
partial: true
partial_reason: "box 3 needs a live earned run on main after merge"
ship: on
owns:
  - "internal/leveler/plan.go"
  - "internal/leveler/aheadhold_test.go"
  - "docs/probes/earned-sorc-andariel-2710-2026-12-07.md"
evidence: "job 20261207-075816-3229d3-208cb0 seed 2710: Telekinesis bought at clvl 11 (Fire Bolt one point ahead, Fire Ball needs 12), table moved to legacy fallback; both Andariel deaths to Dark One adds at clvl 18/19 with no Fire Ball and 154 life"
result: "Diagnosis in docs/probes/earned-sorc-andariel-2710-2026-12-07.md: dominant cause of the earned Sorceress Andariel failures is table drift (bot bug), under-gearing second. Fix: Build.PlanWhy keeps a point when a future row's skill is refused today instead of buying a later row's skill (class-agnostic, no data or knob). Tests: TestAheadPointWaitsForTheNextRow on the Sorceress and Paladin fresh tables (fails without the fix), leveler/points/agency/plandata/scenario-hero/town/d2scenario green. NOT verified live; re-measure with a fresh earned Sorceress on main."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the earned Sorceress of seed 2710 started on sorceress_normal30_atk, was one Fire Bolt point ahead (start skill), and at clvl 11 the planner bought the clvl 23 Telekinesis because Fire Ball needs clvl 12; SelectBuild then moved her to the legacy Charged Bolt table, so she met Andariel at clvl 19 without Fire Ball and with Energy instead of Vitality and died to the adds twice. Done when: a point ahead of the table is held for the next row's level (both classes tested) and the diagnosis is written down.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Diagnosis of the three Andariel attempts with log lines (docs/probes/earned-sorc-andariel-2710-2026-12-07.md)
- [x] #2 Planner holds a point for a level-blocked future row; test on Sorceress and Paladin tables
- [ ] #3 A fresh earned Sorceress on main keeps sorceress_normal30_atk past clvl 12 (live re-run)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
