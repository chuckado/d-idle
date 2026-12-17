---
id: TASK-74365
title: 'land019p7fix: act gate twoWeapons does not panic without gear tables'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T05:13:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 68734000
card: "land019p7fix"
no_milestone: "0.1.9 stack landing (land019), main CI red fix"
branch: agent/land019-p7fix
lane: next
verified: U
owns:
  - "internal/bot/actgate.go"
  - "internal/bot/actgate_notables_test.go"
exclusive: []
contracts: []
result: "twoWeapons (barb019d, actgate.go) called gear.SkillHandsOK on every board assessment, whose table lookup panics with no gear tables: a fake boot halted on 6 panics (main CI red at ce2668dc4, cmd/d2bot TestRunD2DBootsOnFakeAndStopsCleanly). Now empty hands answer false first and missing tables answer false (fail closed: a gate that needs two weapons stays unmet). TestTwoWeaponsWithoutGearTables (child process, empty tables dir, Barbarian and Paladin) panics on ce2668dc4 and passes with the fix (V, local); the boot test passes with no tables (V). Offline only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestTwoWeaponsWithoutGearTables fails on ce2668dc4 and passes with the fix
- [x] #2 cmd/d2bot TestRunD2DBootsOnFakeAndStopsCleanly passes with no gear tables
<!-- AC:END -->
