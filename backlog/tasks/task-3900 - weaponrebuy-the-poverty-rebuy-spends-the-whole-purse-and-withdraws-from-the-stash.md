---
id: TASK-3900
title: 'weaponrebuy: the poverty rebuy spends the whole purse and tops it up from the stash'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-06T19:20:00Z'
updated_date: '2026-12-06T19:20:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 739000
card: "weaponrebuy"
no_milestone: "bug found in live earned Paladin run seed 2601"
branch: agent/weaponrebuy
lane: next
verified: U
owns:
  - "internal/town/rebuy.go"
  - "internal/town/povertyrebuy_test.go"
  - "cmd/d2bot/adapters.go"
  - "internal/env/tuning_bot.go"
evidence: "go test -p 1 ./internal/town ./cmd/d2bot ok (offline, Paladin and Barbarian); live job 20261206-183352-61d8d-c306c6 logs show budget 0"
result: "Poverty rebuy budget was pack gold minus bot.goldFloor (2000), so it was 0 for any hero under 2000 gold: after each death with an abandoned corpse the hero stayed weaponless (clvl 15 Paladin, 190 gold in the pack, 21683 in the stash, 'nothing wearable in stock yet' / over the price cap). Now Town.PovertyRebuy withdraws up to bot.goldFloor from the stash and rebuys with the whole purse. NOT verified live: re-run the earned Paladin seed 2601."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: after a death with an abandoned corpse the rebuy ran with budget 0 and the hero fought without a weapon. Done when: the rebuy buys the weapon from the whole purse, stash included.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Poverty rebuy withdraws from the stash and spends the whole purse (two-class test)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
