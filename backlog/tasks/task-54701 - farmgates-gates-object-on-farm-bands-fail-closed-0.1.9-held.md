---
id: TASK-54701
title: 'farmgates: gates object on farm bands, fail closed (0.1.9, held)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T04:02:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 36904000
card: "farmgates"
no_milestone: "0.1.9 held, never queue before the 0.1.8 cut"
branch: agent/w-farmgates
lane: later
verified: U
result: "Band.Gates + PickWith, fail closed; no shipped band uses gates; effcfg hash a8b1369c3e0e unchanged. Not verified live. HELD for 0.1.9. Runtime-red on old code (origin/main): TestFarmBandGatesFromJSONLowResistNotTaken fails with: gates object not accepted: farmband.json: json: unknown field \"gates\" (old loader rejects unknown fields)."
owns:
  - "internal/plandata/farmband.go"
  - "internal/plandata/farmband_gates_test.go"
  - "internal/bot/plan_farmband.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gates schema + PickWith, fail closed, no shipped band uses it
- [x] #2 tests two classes
<!-- AC:END -->
