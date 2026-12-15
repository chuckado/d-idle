---
id: TASK-1642
title: >-
  bossbehaviour: Andariel by player behaviour (staging portal, retreat and heal,
  corpse run) at the low gate level
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T18:52:00Z'
updated_date: '2026-12-04T22:46:00Z'
labels:
  - bot
  - probe
  - merged-not-verified
dependencies: []
priority: high
ordinal: 737000
card: "bossbehaviour"
no_milestone: "follow-up of arenagates and clips (boss arena family)"
branch: agent/bossbehaviour
lane: next
evidence: docs/probes/boss-behaviour-2026-12-04.md
verified: offline
result: "Round 2 done, still NOT a pass. Kills of 8 (seeds 610-617, Paladin T10 with merc, Mac lab, CHEATED setup, mechanics only, not verified live): clvl 14: before 0, A/A 0, current 1, stairs-room staging 0; clvl 16: before 1, A/A 0, current 1, stairs 1. Differences are inside A/A noise. Round 1 (seeds 600-607): before 0 of 8, after 0 of 8. Behaviours default ON (boss.behaviour, boss.holdRings): kit order, boss run from town, owner Start vs gate skips, stageAt arrival + holdRings (stairs room), crowd retreat line, top-ups, staged potion/crowd/merc-down/potion-burst rules, corpse run. Gaps: merc equip verb in the fork (merc kit not settable), leading the crowd to the doorway, stairs as escape, corpse kite-away."
controls: "see docs/probes/boss-behaviour-2026-12-04.md section 3 (ten lines filled)"
owns:
  - "cmd/d2scenario/bossarena.go"
  - "cmd/d2scenario/bossarena_test.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/kitorder_test.go"
  - "tools/provingground/golden/setup-played.tsv"
  - "internal/combat/safety.go"
  - "internal/combat/fighter.go"
  - "internal/combat/crowd_test.go"
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/bot/death.go"
  - "internal/bot/bosscorpse_test.go"
  - "internal/env/tuning_boss.go"
  - "data/seeds/heldout.json"
  - "docs/probes/boss-behaviour-2026-12-04.md"
  - "internal/boss/run.go"
  - "internal/boss/encounter_test.go"
  - "internal/combat/crowd.go"
  - "internal/bot/geargate.go"
  - "internal/bot/tryban_test.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/adapters.go"
  - "docs/knobs.md"
  - "data/gearTiers/paladin.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "internal/combat/mercfield.go"
  - "internal/bot/earlyexit.go"
  - "internal/bot/earlyexit_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Arena cells run the board boss run (boss run lines) from a town start
- [x] #2 Potion before chicken in a staged fight; corpse recovery after a boss death from the encounter row; tests fail first
- [x] #3 8 seeds 600-607 per arm measured (before/after), result in the probe doc
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
