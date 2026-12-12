---
id: TASK-26414
title: 'act2off: Act 2 offline validation run (Paladin and Sorceress), results and live checklist'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T13:18:00Z'
labels:
  - docs
  - probe
dependencies: []
priority: medium
ordinal: 26101000
card: "act2off"
no_milestone: "probe doc"
branch: agent/act2off
lane: next
controls: TODO
owns:
  - "docs/probes/act2-offline-results-2026-12-10.md"
  - "internal/questboard/act2order_test.go"
exclusive: []
contracts: []
result: "Closed by owner popup 2026-12-12 (all criteria evidenced on main): Offline only, NOT verified live. O1-O7 re-run green on current main (scenario validate, questboard, env, plandata, nav, quest, questspec, talk, task, bot Act 2 tests, reachcheck 0 new flags); new test internal/questboard/act2order_test.go pins the Act 2 order with the knob on and off. Findings and the ranked live checklist: docs/probes/act2-offline-results-2026-12-10.md."
evidence: "docs/probes/act2-offline-results-2026-12-10.md; internal/questboard/act2order_test.go; merge 4f57a3413"
verified: offline
closed_by: owner popup 2026-12-12
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 offline steps O1-O7 re-run on current main and written up with V/U tags
- [x] #2 live-only steps listed with exact commands
<!-- AC:END -->
