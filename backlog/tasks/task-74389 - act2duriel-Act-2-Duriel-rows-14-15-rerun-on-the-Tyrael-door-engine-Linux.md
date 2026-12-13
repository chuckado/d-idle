---
id: TASK-74389
title: 'act2duriel: Act 2 Duriel rows 14/15 rerun on the Tyrael-door engine (Linux)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T19:42:00Z'
labels:
  - bot
  - drill
milestone: m-16
dependencies: []
priority: medium
ordinal: 68741000
card: "act2duriel"
branch: agent/act2-duriel
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/act2-duriel-2026-12-13.md"
  - "internal/task/act2.go"
  - "internal/task/act2tomb_test.go"
  - "internal/bot/goal.go"
  - "internal/bot/waypoints_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 duriel.stepexec Paladin 11 repeat 3 on the tyrael linux binary, run ids recorded
- [ ] #2 drill.act2.duriel run on the same binary, verdict recorded with root cause if RED
- [ ] #3 result line says CHEATED setup, writes after start 0
<!-- AC:END -->
