---
id: TASK-74711
title: >-
  portalearly: in a fight with a portal scroll, open the town portal below a
  knob life line instead of drinking until the chicken line
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T02:21:00Z'
updated_date: '2026-12-17T02:56:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-19
dependencies: []
priority: high
ordinal: 68932000
card: "portalearly"
branch: agent/portalearly
lane: next
verified: U
owns:
  - "internal/combat/safety.go"
  - "internal/combat/safety_test.go"
  - "internal/env/tuning_combat.go"
  - "internal/env/tuning_combat_test.go"
  - "internal/combat/fightend_test.go"
  - "internal/combat/pure_test.go"
  - "internal/combat/sim_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. combat.portalEarlyPct (40) ships ON (0 = off); in a fight, not staged, with a scroll and a cast that is not exposed, life below it and above the chicken line returns TownPortal before any potion. An exposed cast is skipped in decideBase (not downgraded by the guard) so a hardcore hero is never sent to Chicken above the line with the potion on cooldown. Earned run to look at: deaths per hour at the Cathedral, lastSafety (drink-life share), potions60s, 'combat escape blocked' lines."
evidence: "go test -p 1 ./internal/combat ./internal/env; TestPortalEarly (two life bars, hardcore and softcore); three older tests that pinned the drink-first decision now set the knob 0 or expect the portal (fightend_test, sim_test, pure_test)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence: docs/probes/deathsum-2026-12-16.md (seeds 6108/6109, 39 deaths: Cathedral 18, life 1 s before death median 20%, 27 of 39 at or below 25%, 36 of 39 lastSafety drink-life with a scroll in the kit and no portal cast). Cause in code: decideBase returns DrinkLife for life below combat.drinkLifePct (55) whenever a potion is ready and only returns TownPortal with no potion; the chicken line (25) is too late for a pack that takes 15 to 30 life per s. The escapelog keys were NOT in the 12-16 logs (older binary), so the guard verdict is still U; this card does not wait for it. Coordinator order 2026-12-16: smallest change that moves earned Andariel survival; one goal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 new knob combat.portalEarlyPct (default 40, 0 = off) read by decideBase: in a fight, not staged, HasPortal, life below it and above the chicken line returns TownPortal before any potion (meleeCastGuard still downgrades an exposed cast to a drink); hardcore and softcore both; knob value cited in the card as 'combat.portalEarlyPct (40)'; ships ON, no dark knob
- [x] #2 tests on two builds (Sorceress and Paladin tuning/inputs): portal chosen at 39 percent with a scroll and a ready potion, drink at 41 percent, drink when no scroll, guard downgrade still drinks, staged boss fight unchanged, knob 0 keeps the old decision; result says merged, not verified live and names the earned run to look at (deaths per hour at the Cathedral, 'combat escape blocked' lines, lastSafety)
<!-- AC:END -->
