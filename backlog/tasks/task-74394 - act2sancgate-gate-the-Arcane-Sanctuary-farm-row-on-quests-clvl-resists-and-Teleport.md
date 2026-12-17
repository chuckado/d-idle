---
id: TASK-74394
title: >-
  act2sancgate: gate the Arcane Sanctuary farm row on quests, clvl, resists and
  Teleport
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T20:27:00Z'
updated_date: '2026-12-15T21:26:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 68743000
card: "act2sancgate"
branch: agent/act2-sancgate
lane: next
verified: U
evidence: "merged via queue #3199 (commit f4b7e38, 2026-12-13); not verified live"
result: "Normal Sanctuary row gated (cube, staff, Radament cleared; Duriel not cleared; clvl 24; resists 30; needs teleport); summoner chain pre added. Offline only, not verified live. Config hash 06c3ea44b075 -> c39c1d973780 (held until after 0.1.7: done)."
owns:
  - "internal/plandata/progression-normal.json"
  - "data/questspec/act2.json"
  - "internal/bot/plan.go"
  - "internal/bot/plan_gate.go"
  - "internal/bot/plan_gate_test.go"
  - "internal/bot/plan_farmband.go"
  - "internal/bot/resource.go"
  - "internal/bot/leveling.go"
  - "internal/bot/goal.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Config hash changes (06c3ea44b075 -> c39c1d973780): held until after the 0.1.7 cut (done; 0.1.8 published).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Row gate data (quests_cleared, quests_open, min_clvl, min_resist, needs) read by the picker; default unchanged
- [x] #2 Teleport capability by skill name, unknown capability is a load error
- [x] #3 Tests against Sorceress (Teleport) and a no-Teleport hero
- [x] #4 summoner chain pre on cube, staff, Radament
<!-- AC:END -->
