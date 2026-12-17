---
id: TASK-1608
title: 'imbueslot: weigh the Smith imbue slot choice by class'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T04:25:00Z'
updated_date: '2026-12-04T05:45:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 731000
card: "imbueslot"
branch: agent/imbueslot
lane: next
verified: offline
owns:
  - "internal/town/imbue.go"
  - "internal/town/imbue_test.go"
  - "internal/plandata/imbue_slots.go"
  - "internal/plandata/imbue-slots.json"
  - "internal/plandata/chores_defaults_test.go"
  - "docs/town.md"
exclusive: []
result: "PickImbue multiplies the imbue gain by a per-class slot weight (plandata imbue-slots.json), so a weapon or body armor beats boots; offline tests (Paladin, Sorceress), not verified live"
evidence: "docs/town.md update 2026-12-03 (imbueslot); go test ./internal/town ./internal/plandata"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the flat rare score made the weakest worn slot (Chain Boots) win the Smith imbue. Done when: slot weights are data and the pick favours weapon and body armor.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 PickImbue multiplies the gain by a data slot weight; weapon and body armor beat boots
- [x] #2 Tests for Paladin and Sorceress; fail first
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
