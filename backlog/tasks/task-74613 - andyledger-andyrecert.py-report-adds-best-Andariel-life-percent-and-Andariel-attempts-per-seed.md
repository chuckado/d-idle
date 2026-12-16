---
id: TASK-74613
title: 'andyledger: andyrecert.py report adds best Andariel life percent and Andariel attempts per seed'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T16:15:00Z'
labels:
  - ops
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 68864000
card: "andyledger"
branch: agent/andyledger
lane: next
verified: U
owns:
  - "tools/provingground/andyrecert.py"
  - "tools/provingground/andyrecert_test.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Source: docs/probes/earned-andariel-treatment-2026-12-16.md. Goal: Act 1 reads 8 of 10 earned Andariel kills per class on the shipping engine. proposal 8: the next probe doc should need no log passes by hand. Tooling failure of the lab lane: the coordinator briefs a worker; lane-lab does not edit code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 report table has best Andariel life percent and Andariel attempts per seed, read from ledger.jsonl and the bot logs of the run dir, test with a fixture
<!-- AC:END -->
