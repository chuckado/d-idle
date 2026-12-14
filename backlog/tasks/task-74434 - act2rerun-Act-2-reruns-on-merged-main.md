---
id: TASK-74434
title: 'act2rerun: Act 2 reruns on merged main'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T01:59:00Z'
labels:
  - bot
  - probe
milestone: m-16
dependencies: []
priority: medium
ordinal: 68755000
card: "act2rerun"
branch: agent/act2-rerun
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/act2-rerun-2026-12-14.md"
  - "internal/bot/plan_farmband.go"
  - "internal/bot/plan_gate.go"
  - "internal/bot/plan_gate_test.go"
  - "tools/provingground/scenarios/labstat.json"
  - "tools/provingground/scenarios/act2rerun.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Results table in the probe doc
- [ ] #2 Sanctuary gate probe asserts the farm gate line
<!-- AC:END -->
