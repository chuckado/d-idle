---
id: TASK-1817
title: 'palgatefix: Paladin Andariel act gate clvl 18 (T18 kit, merc on, retreat on)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T16:49:00Z'
labels:
  - bot
  - bot-fix
  - unverified-live
  - lane-bot
dependencies: []
priority: medium
ordinal: 1807000
card: "palgatefix"
no_milestone: "owner decision 2026-12-05"
branch: agent/palgatefix
lane: next
verify: live
verified: arena
evidence: "docs/probes/nav-stall-2026-12-05.md (clvl 18: 10 of 10 on fresh seeds 1500-1509, 95 percent interval 69-100); docs/probes/paladin-gate-confirm-2026-12-05.md (7 of 10 before the swing fix, 18/T10 6 of 8, 16/T10 3 of 8); docs/probes/paladin-damage-experiment-2026-12-04.md section 7 (clvl 14 alone 4 of 8)"
controls: "Sorceress row unchanged at 18; melee archetype (barbarian, amazon, assassin, druid) unchanged at 15/14; necromancer row untouched; the game's own boss floor (boss_levels.go) untouched"
result: "Paladin Andariel gate 18/18 (potions 6, torso, requiresRetreat; noRetreatLevel 21 kept, U). Owner decision 2026-12-05. Evidence is arena only (Mac lab, kit-solid arena, CHEATED setup: SETUP-EQUIPPED kit, level not EARNED), so mechanics and direction; the 10 of 10 gives a lower bound of 69 percent, not a rate. go test of plandata, questboard, boss, gclock, d2scenario and bot pass. Not verified live in an earned run."
owns:
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
  - "docs/questboard.md"
  - "docs/research/realtime-pacing-2026-12-04.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-05: the Paladin gate moves from clvl 15/14 to 18 on the arena evidence in the card's evidence line. Done when: actgates.json Paladin row is 18/18, tests encode it, the pacing doc and questboard doc say so.
<!-- SECTION:DESCRIPTION:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
