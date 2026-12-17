---
id: TASK-4163
title: >-
  monkgate: Monastery Gate deaths: fight before the retry wait of a failed field
  step
status: Verify
assignee:
  - live-agent
created_date: '2026-12-06T20:30:00Z'
updated_date: '2026-12-07T01:29:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 4163000
card: "monkgate"
no_milestone: "bug found in live earned Paladin run seed 2601"
branch: agent/monkgate
lane: next
ship: on
verified: U
owns:
  - "internal/bot/failfight.go"
  - "internal/bot/failfight_test.go"
  - "internal/bot/loop.go"
  - "internal/bot/runner.go"
  - "internal/env/tuning_bot.go"
  - "docs/probes/monkgate-2026-12-06.md"
evidence: "job 20261206-183352-61d8d-c306c6 (fresh earned Paladin, seed 2601, Mac lab): 11 of 12 deaths in the Monastery Gate arrival nook; offline test TestFailedStepFightsBeforeTheWait (Paladin, Sorceress)"
result: "Cause: all 11 Monastery Gate deaths (clvl 13-18, merc alive, 4-8 Minor potions, def 5-40) came within seconds of the arrival from Tamoe Highland: the walk to the Outer Cloister failed (gate door unreachable from the nook with the pack around, no exit to that level) and Runner.fail slept bot.noExitCoolSec 20 s among 5-16 Dark Stalkers with 0 casts. Fix: knob bot.failFightN (3, ON, class generic): a failed field step with that many hostiles within bot.clearRadius sweeps in place before the wait; failure count kept. Not build-specific. Tests: TestFailedStepFightsBeforeTheWait (Paladin, Sorceress); go vet and go test internal/bot, internal/env on the worker host. NOT verified live yet: run 20261206-200220-173a4b-f1fcec (M1, same row and seed) started, result pending. Analysis docs/probes/monkgate-2026-12-06.md."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a fresh earned Paladin (job 20261206-183352-61d8d-c306c6) died 11 times at clvl 13 to 17 in the Monastery Gate, each time within the first seconds of arriving from Tamoe Highland: the walk to the Outer Cloister failed at the arrival nook (gate door unreachable, "no exit to that level") and the failure path slept bot.noExitCoolSec (20 s) among 5 to 16 Dark Stalkers, mode moving, 0 casts, no portal (cast guard: 3+ adjacent). Done when: a failed field step with bot.failFightN hostiles within bot.clearRadius fights in place before the retry wait (class generic, knob ON), tested on two classes, and a fresh earned Paladin run is started with the job id handed back. Analysis: docs/probes/monkgate-2026-12-06.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Per-death analysis of the 12 deaths (pack, hero stats, merc, belt, retreat rules) in docs/probes/monkgate-2026-12-06.md
- [x] #2 Knob bot.failFightN (3, ON): a failed field step with that many hostiles near sweeps before the wait; failure count kept; offline test on Paladin and Sorceress
- [x] #3 Fresh earned Paladin lab run started (job id in the result)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
