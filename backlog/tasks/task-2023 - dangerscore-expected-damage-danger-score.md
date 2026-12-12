---
id: TASK-2023
title: 'dangerscore: an expected damage danger score as one more input of the safety decision'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
milestone: m-21
dependencies: []
priority: medium
ordinal: 2023000
card: "dangerscore"
branch: agent/dangerscore
lane: later
owns:
  - "internal/combat/danger.go"
  - "internal/combat/danger_test.go"
  - "internal/combat/dangerwire.go"
  - "internal/combat/dangerwire_test.go"
  - "internal/combat/safety.go"
  - "internal/combat/crowd.go"
  - "internal/combat/fight.go"
  - "internal/combat/fighter.go"
  - "internal/combat/dodge.go"
  - "internal/env/tuning_combat.go"
  - "docs/knobs.md"
  - "docs/probes/dangerscore-2026-12.md"
  - "docs/research/danger-score-2026-12-05.md"
  - "docs/research/danger-score-fight-decisions-2026-12-08.md"
  - "docs/probes/dangerscore-2026-12.rows.json"
  - "data/darklaunch/combat.dangerScore.json"
  - "data/seeds/heldout.d/dangerscore.json"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/smokegame.go"
  - "cmd/d2scenario/herostage_test.go"
exclusive: []
contracts: []
result: "Closed by owner popup 2026-12-12 (all criteria evidenced on main): Pure score (internal/combat/danger.go), nine combat.danger* knobs, dark (combat.dangerScore 0) with its dark-launch row; Andariel hit 15.2 vs measured 17 to 23 (fits within 30 percent only with her poison slot; physical alone is 37 percent under); life_pct setup defect fixed (hero starts at 35 percent, test). Arena 2026-12 (80 runs, 8 seeds x Paladin/Sorceress x clvl 14/18, A/A, writes after start 0, verified in the lab runner): 0 deaths in every arm, kills inside A/A noise, pinned time equal or higher with the score on: NOT enabled, recommendation leave dark until a row that kills the hero exists."
evidence: "internal/combat/danger.go; internal/combat/danger_test.go (Fallen, Andariel rows); data/darklaunch/combat.dangerScore.json; merge 9f67ff9c1"
verified: offline
closed_by: owner popup 2026-12-12
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay decides danger by the damage nearby monsters can deal in the next 2 seconds against the life above the chicken line (Core/Me.js:578-900); we decide by counts and life percent, and the Neo incident was a count rule choosing a retreat the hero could not walk. Done when: a pure function exists, its Andariel hit is within 30 percent of the measured 17 to 23, and a knob wires it in off.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 first step: check the monstats percent reading of the damage columns against the measured Andariel hit; stop and report if it does not fit
- [x] #2 table test: Fallen pack, Andariel, Dark Archer pack, for two classes (resist term differs); knob default 0 with a dark launch row
<!-- AC:END -->
