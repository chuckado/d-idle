---
id: TASK-36101
title: >-
  padfix: Arcane Sanctuary pad hop handles all four pad classes, twin and jump
  from the pad
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T18:43:00Z'
updated_date: '2026-12-15T20:45:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 34151000
card: "padfix"
branch: agent/padfix
lane: next
verified: U
evidence: "merged via queue #2729 (commit 9da7e94, 2026-12-10); not verified live"
result: "Pad hop uses classes 192, 304, 305, 306 (table in pads.go), twin = same class nearest within one room, prefers the pad whose twin is nearest the goal, jump measured from beside the pad. Offline sim tests only (Paladin, Sorceress); not verified live."
owns:
  - "internal/nav/pads.go"
  - "internal/nav/pads_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Pad hop covers classes 192, 304, 305, 306 from one table
- [x] #2 Twin chosen as same-class pad in the same room; hop prefers the pad whose twin is nearest the goal
- [x] #3 Jump measured from beside the pad, short pairs (under 12) are seen
- [x] #4 Tests for Paladin and Sorceress pass, config hash unchanged
<!-- AC:END -->
