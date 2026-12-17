---
id: TASK-3210
title: >-
  potionloop2: the earned Andariel runs equip, the tower keeps a thinned kit and
  a road floor out of reach heals itself
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T22:00:00Z'
updated_date: '2026-12-06T22:12:00Z'
labels:
  - bot
  - bug
  - unverified-live
  - lane-bot
dependencies: []
priority: high
ordinal: 736000
card: "potionloop2"
no_milestone: "release gate earned-leveling path"
branch: agent/potionloop2
lane: now
verified: U
ship: on
owns:
  - "internal/task/route.go"
  - "internal/task/world.go"
  - "internal/task/kitslack_test.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/kitrelax.go"
  - "internal/bot/kitrelax_test.go"
  - "internal/bot/runner.go"
  - "internal/env/tuning_route.go"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/golden/setup-banked.tsv"
evidence: "offline: go test -p 1 ./internal/task ./internal/bot ./internal/supply ./internal/town ./internal/env (worker host, nice 19). Diagnosis from the bot logs and tap logs of jobs 20261206-152559-270820-b52af1 and 20261206-152619-270d5d-21b61f (seed 2600, arms A and B)."
result: "Diagnosis: the potion guard loop was a symptom. Both earned runs never equipped anything (the scenario set resource.pointsDecisions 1 but not resource.gearDecisions 1, so the player gear policy held): clvl 19-20 in the starter weapon and shield, no torso, no belt (4 belt boxes, carry limit 4 + 2 pack = 6, the Andariel floor 8 clamped to 6, road floor 5), defence 5; the act gate read gate_torso, the board margin read too_hard and every tap of Andariel was refused ('You would likely lose to Andariel'). Potions burned because the shop sells Minor Healing only (30 life of 271-291) and a naked hero drinks at about 55 percent life; gold was never the limit (the purse is banked down to 3000, visits buy the floor and stop). Fix: (1) levelfresh andariel-a/-b set resource.gearDecisions 1; (2) the Forgotten Tower uses the mid-route verdict like the road (halved potion floors when leaving or hopping from a field; 'leaving guarded area 23 first (2 healing potions < 5)' sent the hero home every visit); (3) self-heal knob route.kitRelaxMin (30 game minutes, ships on): a road floor not held for that long forgives one more potion until the floor is held again; boss gate strict. Class-agnostic, tested Paladin and Sorceress. Live: see the verification job in the report, NOT verified live by this agent."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: earned Paladin runs on tip f55babbfb still sat at clvl 19-20 between town and the field after potionloop (TASK-3090). Done when: a fresh earned Paladin run shows the road guard open and the Andariel fight started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Offline tests on two classes: Forgotten Tower leave verdict halves the kit, relax lowers the floor by one never below one, self-heal clock fires after the knob minutes, restarts when the floor is held, knob 0 is off
- [x] #2 Scenario rows level.fresh-andariel-a/-b set resource.gearDecisions 1, setup golden regenerated
- [ ] #3 Live fresh-Paladin earned run on the Mac lab: route guard open, then the Andariel fight starts (writes after start 0)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
