---
id: TASK-59911
title: 'bandfix: Tamoe and Pit 2 farm band for clvl 14-16 (gated, 0.1.9 held)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T16:00:00Z'
updated_date: '2026-12-15T21:23:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 59503000
card: "bandfix"
no_milestone: "0.1.9 held, never queue before the 0.1.8 cut"
branch: agent/land019-p4
lane: later
verified: U
evidence: "merged via queue #3157 (commit cb1131f, 2026-12-13); not verified live"
result: "Band tamoe_pit2_late (Tamoe 7, Pit 2 16; clvl 14-16; minLife 126 caster / 168 martial; fallback:true) in both families: a fallback band sorts before the first step whose window holds its first level, so it applies only when Catacombs (caster) or Jail/Catacombs (martial) are excluded; new Band.Fallback field. Test red on the old ordering (4 failures with Catacombs open), green now. Caster at clvl 17 has only the Catacombs row (same as before). effcfg hash 4857ddc3029e (was bfaf8094fdc6). Needs farmgates (agent/w-farmgates2). Not verified live."
owns:
  - "internal/plandata/farmband.json"
  - "internal/bot/plan_farmband_late_test.go"
  - "internal/bot/plan_farmband.go"
  - "internal/plandata/farmband.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/sme/xp-per-hour-normal-act1-2-2026-12-11.md section 7 item 2. Needs the farmgates schema (agent/w-farmgates2).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gated band tamoe_pit2_late for the caster and martial families, clvl 14-16
- [x] #2 two-class test (Sorceress, Barbarian) red on the old data, fail closed
<!-- AC:END -->
