---
id: TASK-3870
title: 'mercchores: Act 1 merc never blocks progress, revive as a town chore'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-06T23:30:00Z'
updated_date: '2026-12-06T23:59:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 734000
card: "mercchores"
no_milestone: "owner direction 2026-12-06 (Kolbot and SoloLeveling merc handling)"
branch: agent/mercchores
lane: next
verified: U
partial: true
partial_reason: "paid Act 1 hire not wired (no hire window reader); lab results pending when the card was handed in"
ship: on
owns:
  - "internal/questboard/readiness.go"
  - "internal/questboard/readiness_test.go"
  - "internal/bot/actgate.go"
  - "internal/bot/actgate_test.go"
  - "internal/env/tuning_quests.go"
  - "internal/env/tuning_merc.go"
  - "internal/town/chores.go"
  - "internal/town/town.go"
  - "internal/town/mercrevive_test.go"
  - "internal/bot/contracts.go"
  - "cmd/d2bot/adapters.go"
  - "cmd/d2bot/mercwire.go"
  - "cmd/d2bot/mercwire_chores_test.go"
  - "cmd/d2bot/boss.go"
  - "internal/boss/script.go"
  - "internal/boss/run.go"
  - "internal/boss/act1.go"
  - "internal/boss/mercwatch_test.go"
  - "internal/combat/mercfield.go"
  - "internal/combat/fighter.go"
  - "internal/combat/mercfield_test.go"
  - "data/seeds/heldout.d/mercchores.json"
evidence: "bot log line 'act gate met over the margin wall: the boss may start' and the Andariel chunk starting without a living merc; town chore step mercrevive with 'merc: revived'"
result: "Offline, not verified live yet. Act gate met (merc-less level while no merc lives) turns a margin wall into risky (quests.gateOverWall 1, reasons gate_met and margin_low; auto-start still safe only); town step mercrevive runs the revive again right after the repair; Andariel script MercWatchOff (merc-down leave off for her run); merc-down leave at most once per merc.leaveGapSec 5 s. Build-specific: none (act gate levels stay in plandata actgates.json; MercWatchOff is boss data on the Andariel script). Tests Paladin and Sorceress (merc dead, none, alive; under gate; knob off). Lab started: fresh earned Paladin seed 2601 on M4 job 20261206-183352-61d8d-c306c6; arena base vs tip clvl 18 on M1, seeds data/seeds/heldout.d/mercchores.json, Paladin base 20261206-182942-543f5-8dbbed, the other arms queued (~/.cache/mercchores/jobs.txt). NOT done: paid Act 1 hire (no hire window reader in d2d; production hirer is nil)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a fresh earned Paladin run (job 20261206-164348-2d32c7-6aa619) at clvl 20 met the Andariel act gate but every tap was refused: "You have a dead merc and would likely lose to Andariel: too hard" (the margin model walled it with the merc alive too). Owner direction 2026-12-06: adopt Kolbot and SoloLeveling (ideas only): no gating of progress on the merc, revive and hire as town chores, merc watch off for Andariel, mid-fight merc trips rate limited.
Done when: a met act gate lifts the margin wall to risky (merc dead, none or alive), the town chores revive first and again right after repair, the merc-down leave rule is off for the Andariel fight and spaced 5 s elsewhere, tests on two classes pass, one fresh earned Paladin run is started on the Mac lab and a Verified-kit regression (Paladin and Sorceress clvl 18, 12 seeds each, base vs tip) is queued.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Readiness: act gate met (merc-less level without a living merc) turns a margin wall into risky with reasons gate_met and margin_low (knob quests.gateOverWall 1); Paladin and Sorceress, merc dead/none/alive, under-gate and knob-off cases tested
- [x] #2 Town chores: merc revive runs first and again right after repair (step mercrevive), never a trip only for the merc when gold is short
- [x] #3 Merc watch off for the Andariel fight (script data), merc-down leave at most once per merc.leaveGapSec (5) s
- [x] #4 go vet and go test of the changed packages, tools/preflight-local.sh clean
- [x] #5 Lab: one fresh earned Paladin run started on the Mac lab, Verified-kit regression base vs tip queued (job ids in result)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
