---
id: TASK-74339
title: 'navracefast: cut internal/nav -race time under the gate limit'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T20:36:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: high
ordinal: 68729000
card: "navracefast"
no_milestone: "test speedup, no behaviour change"
branch: agent/navracefast
lane: next
verified: U
owns:
  - "internal/nav/transition_acts_test.go"
  - "internal/nav/coverage_test.go"
  - "internal/nav/execpairs_test.go"
  - "internal/nav/transition_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Gate go-race timed out at 600 s (task act2nav).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Under -race the slowest nav tests run a reduced deterministic subset; normal build unchanged
- [ ] #2 Mutation still fails the reduced tests
- [ ] #3 Package under -race under 300 s on a quiet worker host
<!-- AC:END -->
