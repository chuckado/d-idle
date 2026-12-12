---
id: TASK-71911
title: 'potionA: potion policy A, heal-only trips stop burning portal scrolls'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T04:28:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 25638000
card: "potionA"
no_milestone: "held 0.1.9 stack branch"
branch: agent/potionA
lane: next
ship: on
evidence: town trip log lines with reason 'heal-only' fewer; scrolls bought per hour
verified: U
owns:
  - "internal/resource/town.go"
  - "internal/resource/tuning.go"
  - "internal/resource/policy_test.go"
  - "internal/env/tuning_resource.go"
  - "docs/knobs.md"
  - "docs/resource.md"
exclusive: []
contracts: []
knob:
  - "resource.healPortalPct"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 heal-only trip rule with knob resource.healPortalPct (35), two-build test red on old code
- [ ] #2 knob table and effcfg hash recorded
<!-- AC:END -->
