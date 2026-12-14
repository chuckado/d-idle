---
id: TASK-74445
title: 'earned-baseline: Earned Act 1 baseline, fresh Paladin and Sorceress to Andariel on the shipping engine'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T03:59:00Z'
labels:
  - docs
  - probe
dependencies: []
priority: high
ordinal: 68759000
card: "earned-baseline"
no_milestone: "one-off owner measurement 2026-12-14"
branch: agent/earned-baseline
lane: next
verify: live
verified: U
controls: TODO
owns:
  - "docs/probes/earned-act1-baseline-2026-12-14.md"
contracts: []
result: "Overnight 2026-12-14 on commit d7bce58f6: Paladin 0 of 2 (6100, 6101), Sorceress 0 of 1 (6117), all Earned, writes after start 0; 6102 to 6104 not run (window too short). Run live on the worker host, not re-run here. Doc docs/probes/earned-act1-baseline-2026-12-14.md."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Seeds from the registered andyrecert.json set, none run before
- [x] #2 Runs executed at the 00:00 window on the shipping engine, zero setup writes
- [x] #3 Doc with per-seed table, k of n per class, failure patterns, comparison with 12-10
<!-- AC:END -->
