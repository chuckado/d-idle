---
id: TASK-22100
title: 'gatefix: pin attended B03 and B12 floors, correct the inert claims in the gate registers'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T18:00:00Z'
updated_date: '2026-12-08T18:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 735600
card: "gatefix"
no_milestone: "follows gatesyn (user directive 2026-12-08)"
branch: agent/gatefix
lane: next
verified: U
owns:
  - "docs/research/gates-B-bosses-plan-2026-12-08.md"
  - "docs/research/gates-synthesis-2026-12-08.md"
  - "internal/boss/attended_floors_test.go"
evidence: "readers found by grep (V); new tests pass offline"
result: "attended_floors_test.go pins Blood Raven clvl floor (B03) and Andariel minPotions 3 (B12) for Sorceress and Paladin. Registers B and synthesis corrected: B03, B11, B12 are not inert (readers cited), verdict REMOVE to KEEP; B20 untouched. Behaviour unchanged. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: three register REMOVE candidates were not inert. Done when: floors pinned by tests and the docs corrected.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tests pin the attended B03 and B12 floors for two classes
- [x] #2 Registers and synthesis corrected with readers, verdicts KEEP
<!-- AC:END -->
