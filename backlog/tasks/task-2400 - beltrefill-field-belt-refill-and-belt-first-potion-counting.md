---
id: TASK-2400
title: 'beltrefill: field belt refill and belt-first potion counting for the road guard and the kit gate'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-05T23:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: high
ordinal: 770000
card: "beltrefill"
no_milestone: "follows packbuffer"
branch: agent/beltrefill
ship: on
lane: next
verified: U
partial: true
partial_reason: "labs were full: arm C (caster buffer on) and seeds 4008-4015 not run; the caster buffer stays off"
evidence: "log line `belt refill: moved N potions from the pack`; row route.manakitfit-sorc seeds 4000-4015 (data/seeds/heldout.d/beltrefill.json)"
result: "Offline part done: the field belt fill (beltFillStep) now has knobs resource.beltRefillSec and resource.beltRefillRadius, its urgent radius covers a mana gap and a healing belt under the kit minimum (was: healing belt empty), and the road guard and kit gate count pack potions only when the belt cannot take them or a fill moved nothing. Lab: arm B 0 deaths in 8 seeds (4000-4007, M4), arm A 0 in 4 (M1), arm C not run; see docs/probes/belt-refill-2026-12-05.md. Not verified on a live game."
owns:
  - "internal/bot/resource.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/kitgate.go"
  - "internal/bot/runner.go"
  - "internal/bot/beltfill_test.go"
  - "internal/bot/beltrefill_test.go"
  - "internal/env/tuning_resource.go"
  - "internal/resource/tuning.go"
  - "cmd/d2bot/resource_test.go"
  - "internal/d2/classtraits.json"
  - "data/seeds/heldout.d/beltrefill.json"
  - "docs/probes/belt-refill-2026-12-05.md"
  - "backlog/tasks/task-1792 - roadmanasupply-why-the-Sorceress-runs-out-of-mana-potions-on-the-Monastery-road.md"
  - "backlog/tasks/task-1901 - packbuffer-a-pack-buffer-of-potions-separate-from-the-belt.md"
  - "cmd/d2bot/adapters.go"
  - "data/seeds/heldout.json"
  - "docs/probes/pack-buffer-2026-12-05.md"
  - "docs/research/pack-buffer-2026-12-05.md"
  - "internal/bot/contracts.go"
  - "internal/bot/loop.go"
  - "internal/bot/packbuffer.go"
  - "internal/bot/packbuffer_test.go"
  - "internal/d2/classtraits.go"
  - "internal/d2/classtraits_test.go"
  - "internal/resource/policy_test.go"
  - "internal/resource/town.go"
  - "internal/resource/types.go"
  - "internal/town/chores.go"
  - "internal/town/packbuffer.go"
  - "internal/town/packbuffer_test.go"
  - "internal/town/town.go"
exclusive: []
contracts: []
updated_date: '2026-12-07 21:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: pooled 24 seeds on route.manakitfit-sorc, the Sorceress pack buffer raised deaths (8 off, 15 on); 13 of 15 died at the Monastery Gate with potions unused in the pack and a thin belt. Only belt potions can be drunk in a fight, and the guard counted pack potions. Done when: a refill moves pack potions to free belt slots when nothing is near, the guard counts belt first, and the caster buffer default follows the new death check.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 offline tests, two classes (Sorceress mana column, Paladin healing column): belt gap + pack potion + quiet refills, monsters near does not, empty pack does not
- [x] #2 the guard and the kit gate count belt potions; pack potions count only when the belt cannot take them or the fill is stuck
- [x] #3 knobs resource.beltRefillSec and resource.beltRefillRadius, knob count test bumped
- [ ] #4 seeds registered first; three arms run on the lab; deaths, blocked lines and kills per arm in the probe doc
- [ ] #5 caster pack buffer default set by the pass rule (C deaths not above A)
<!-- AC:END -->
