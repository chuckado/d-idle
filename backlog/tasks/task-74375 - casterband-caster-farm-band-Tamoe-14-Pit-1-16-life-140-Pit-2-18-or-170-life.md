---
id: TASK-74375
title: 'casterband: caster farm band Tamoe 14, Pit 1 16 (life 140), Pit 2 18 or 170 life'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T16:50:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 68739000
card: "casterband"
no_milestone: "0.1.9 cut owner decision 2026-12-13"
branch: agent/casterband
lane: next
ship: on
evidence: farm band pick log line (band id caster_*_late) in the next night run
verified: U
owns:
  - "internal/plandata/farmband.json"
  - "internal/plandata/farmband_test.go"
  - "internal/bot/plan_farmband_late_test.go"
exclusive: []
contracts: []
result: "Caster family and Sorceress fallback rows (Catacombs guard-closed): Tamoe 14-15 (life 126) and hold 16-17, Pit 1 16-17 (life 140), Pit 2 early 16-17 (life 170), Pit 2 18-21 (life 140); replaces tamoe_pit2_late for those two families only. Barbarian, Paladin and martial rows unchanged and pinned (TestFarmBandLateRowsPerFamily). effcfg config hash e695d04cfde3 -> 3f83f9af5ac0. Tested offline, not verified live. Finding: the shipped Barbarian rows overlap so Tamoe wins at clvl 16-17 over Pit 1 and Pit 2 never shows; pinned as is, owner call."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-13 (SME note sme-caster-band-2026-12-12). No contract names the band. Done when tests and preflight are clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 caster and sorceress rows: Tamoe from clvl 14, Pit 1 from 16 with life 140, Pit 2 from 18 or from 16 with life 170
- [x] #2 Barbarian rows unchanged and pinned; paladin and martial rows unchanged
- [x] #3 tests on Sorceress and Necromancer; new effcfg config hash recorded
<!-- AC:END -->
