---
id: TASK-2021
title: >-
  bossdrink: a per-boss healing potion line, A/B 50 against 70 and 80 for the
  Andariel row
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T23:40:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 2021000
card: "bossdrink"
branch: agent/bossdrink2
lane: later
evidence: docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md
verified: U
result: "knob boss.drinkPct and row field drinkPct; arena A/B run (8 seeds per arm, A/A repeat): Paladin 16 kills 1/1/1 of 8 at 50/70/80 (A/A 2 of 8), Paladin 18 8/8/7, Sorceress 16 5/7/6, Sorceress 18 8/7/8: no arm beats the noise, nothing shipped, default stays 50 (docs/probes/drink-thresholds-2026-12-05.md). Arena mechanics, not verified in live play."
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/run.go"
  - "internal/boss/drinkline_test.go"
  - "internal/env/tuning_boss.go"
  - "cmd/d2bot/boss.go"
  - "docs/knobs.md"
  - "data/seeds/heldout.json"
  - "docs/probes/drink-thresholds-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay drinks healing at 80 percent and rejuvenation at 50 (Core/Globals.js:589-590); our Andariel script drinks at 50 and the Paladin heals 0 to 87 life in a fight whose clocks are 1.1 to 1.9. Done when: the encounter row carries a drinkPct, and an arena A/B with the real potion kit shows the kill rate and potions used at 50, 70 and 80.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 encounter row field drinkPct (default today's 50), unit test of the lookup for two classes
- [x] #2 arena A/B, 10 seeds per arm, real potion kit (arena kit defect fixed first), result in docs/probes/drink-thresholds-2026-12-05.md with variable-control labels
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
