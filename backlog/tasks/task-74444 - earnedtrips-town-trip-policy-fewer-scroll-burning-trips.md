---
id: TASK-74444
title: 'earnedtrips: town trip policy, fewer scroll-burning trips'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T03:31:00Z'
updated_date: '2026-12-15T22:33:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 68758000
card: "earnedtrips"
branch: agent/earned-trips
lane: next
verified: U
evidence: "merged via queue #3249 (commit 9c9f801, 2026-12-14); not verified live"
owns:
  - "internal/resource/town.go"
  - "internal/resource/preengage.go"
  - "internal/resource/types.go"
  - "internal/resource/tuning.go"
  - "internal/resource/sim.go"
  - "internal/resource/sim_test.go"
  - "internal/resource/trips_sim_test.go"
  - "internal/env/tuning_resource.go"
  - "internal/bot/goal.go"
  - "cmd/d2bot/resource_test.go"
exclusive: []
contracts: []
result: "Offline only, NOT verified live. Simulator hour far from town (U shape): clvl 8 Sorceress 24 -> 11 trips/scrolls, 358 -> 530 kills; clvl 12 Paladin 14 -> 11 trips, 507 -> 516 kills, deaths 0. The 1438 heal-below-resume-line log lines are in-town visits (goal.go choresStep, no scroll); scrolls go on field trips and emergency portals. New knob tripTownSec (90); PreEngage and goal lowLifeGate hysteresis via tripHealPct (hardcore: set it to engageLifePct for the old rule). Lab confirmation: one fresh Sorceress hour comparing portal counts."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Starved caster with a fallback attack rests instead of a scroll trip (tripTownSec)
- [x] #2 Potionless poor hero heals by portal only below tripHealPct; FieldHealHold in the goal low-life gate
- [x] #3 Simulator counts scrolls and trip minutes; Sorceress and Paladin one-hour replays
<!-- AC:END -->
