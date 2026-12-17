---
id: TASK-54701
title: 'farmgates: gates object on farm bands, fail closed (0.1.9, held)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T04:02:00Z'
updated_date: '2026-12-15T21:23:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 36904000
card: "farmgates"
no_milestone: "0.1.9 held, never queue before the 0.1.8 cut"
branch: agent/land019-p4
lane: later
verified: U
evidence: "merged via queue #3157 (commit cb1131f, 2026-12-13); not verified live"
result: "Band.Gates + PickWith, fail closed; no shipped band uses gates; effcfg hash bfaf8094fdc6 unchanged (a8b1369c3e0e was stale; same on the old tip). Runtime wiring: Plan.Gated + PickOptions.Hero (farmHero from the snapshot Resist and MaxLife), tests in internal/bot/plan_farmgates_test.go. Not verified live. HELD for 0.1.9. Runtime-red on old code (origin/main): TestFarmBandGatesFromJSONLowResistNotTaken fails with: gates object not accepted: farmband.json: json: unknown field \"gates\" (old loader rejects unknown fields). Runtime-red wiring test: TestFarmGatesRuntimeTakenOnlyWhenMet in internal/bot/plan_farmgates_runtime_test.go, run on the old tip 12b2ea7ef plus only the plandata.FarmBandOverride seam: FAIL 'sorceress meeting the gate: got Throne of Destruction, want the gated band (area 2)'."
owns:
  - "internal/plandata/farmband.go"
  - "internal/plandata/farmband_gates_test.go"
  - "internal/bot/plan_farmband.go"
  - "internal/bot/plan.go"
  - "internal/bot/goal.go"
  - "internal/bot/leveling.go"
  - "internal/bot/resource.go"
  - "internal/bot/plan_farmgates_test.go"
  - "internal/bot/plan_farmgates_runtime_test.go"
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
