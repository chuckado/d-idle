---
id: TASK-25702
title: 'defaultplan: class default plan for a hero with none'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T22:56:00Z'
updated_date: '2026-12-08T23:37:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 25601000
card: "defaultplan"
no_milestone: "follow-up of the soak stall analysis, user decision 2026-12-08"
branch: agent/defaultplan
lane: next
ship: on
evidence: "log line 'plan: no plan chosen, using the class default' then auto-alloc lines in the next soak"
verified: U
result: "A hero with no plan (no lock, no switch, no respec) gets its class default plan: catalogue classDefault per class (validated), locked with source=default by Desk.AutoAllocOnce, logged once, then spent like a chosen plan; unknown class errors naming it; a player choice replaces it without a respec; Plan page line Using the default plan: change anytime. Build-specific data: build-catalog.json classDefault. Barbarian default is experimental. V offline (Go tests Paladin and Sorceress, plancheck fixture); NOT verified live."
owns:
  - "internal/points"
  - "internal/plandata/catalog.go"
  - "internal/plandata/catalog_test.go"
  - "internal/plandata/build-catalog.json"
  - "cmd/d2bot/autoallocwire.go"
  - "cmd/d2bot/autoallocwire_test.go"
  - "internal/watch/web/points.js"
  - "tools/uishots/fixtures_builds.go"
  - "tools/uishots/plancheck.py"
  - "docs/autoalloc.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
No plan chosen means points banked forever (soak hero at 49 life, Fire Bolt 1). Done when the default is set from data and spent like a chosen plan.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A hero with no plan is given the class default plan (catalogue classDefault), logged once
- [x] #2 Chosen plans untouched; a later player choice replaces the default
- [x] #3 Plan page says 'Using the default plan: change anytime'
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
