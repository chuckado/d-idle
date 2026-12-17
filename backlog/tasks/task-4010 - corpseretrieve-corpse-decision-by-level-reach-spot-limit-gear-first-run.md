---
id: TASK-4010
title: 'corpseretrieve: corpse decision by level reach, per-spot run limit, gear-first run, honest retrieval check'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-06T19:45:00Z'
updated_date: '2026-12-06T19:45:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 739100
card: "corpseretrieve"
no_milestone: "bug found in live earned Paladin run seed 2601"
branch: agent/corpseretrieve
lane: next
verified: U
ship: on
knob: bot.corpseSpiralRun
owns:
  - "internal/bot/death.go"
  - "internal/bot/deathlog.go"
  - "internal/bot/runner.go"
  - "internal/bot/geargate.go"
  - "internal/bot/goal.go"
  - "internal/bot/corpsereach_test.go"
  - "internal/bot/routeguard_test.go"
  - "internal/env/tuning_bot.go"
  - "data/darklaunch/bot.corpseSpiralRun.json"
  - "docs/deathspiral.md"
evidence: "bot log: 'corpse decision' with gearFirst/lost fields, 'corpse: gear-first town trip', 'corpse attempt ... retrieved', 'gave up on this death spot after N corpse runs', 'monster level N is out of reach'"
result: "Live job 20261206-183352-61d8d-c306c6 (9 deaths): the Stony Field body was abandoned at clvl 7 by the plan enter level (8); two Monastery Gate runs failed but counted as retrieved (equip count taken before the chores equipped gear), so no reset moved those bodies to town; the gear gate (no weapon) closed the road to the body. Fixed: reach rule bot.corpseReachLvl 2, count before each run, gear-first rebuy when the gate is closed, kit-only guard refusals wait for the after-death chores, bot.corpseSpotTries 3 per spot (12 h). Spiral/crowd -> gear-first run is dark (bot.corpseSpiralRun 0). Class-agnostic; tests Paladin and Sorceress. NOT verified live: re-run the earned Paladin seed 2601."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the fresh earned Paladin left its worn set on bodies it could have fetched. Done when: the corpse decision is by level reach, failed runs are not counted as retrievals, the gear gate cannot close the road to the body, runs per spot are capped, and the spiral case can become a gear-first run behind a dark knob.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Corpse reach rule by monster level (plan enter level fallback), two-class test
- [x] #2 Retrieval counted from just before each run; gear-first rebuy when the gear gate is closed
- [x] #3 Per-spot corpse run limit bot.corpseSpotTries (Kolbot style), two-class test
- [x] #4 Spiral/crowd gear-first run behind dark knob bot.corpseSpiralRun with darklaunch row; ban lifted only for that run
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
