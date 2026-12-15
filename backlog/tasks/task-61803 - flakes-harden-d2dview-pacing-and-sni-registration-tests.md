---
id: TASK-61803
title: 'flakes: harden d2dview pacing and sni registration tests'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T16:24:00Z'
updated_date: '2026-12-15T21:00:00Z'
labels:
  - bot
  - bug
milestone: m-16
dependencies: []
priority: medium
ordinal: 59504000
card: "flakes"
branch: agent/flakes
lane: next
verified: U
evidence: "merged via queue #2933 (commit 7d32d31, 2026-12-11); not verified live"
owns:
  - "cmd/d2dview/pacing_test.go"
  - "internal/dbusmini/sni/sni_test.go"
exclusive: []
contracts: []
result: "Both tests now end on event or frame count with a 20-30 s upper bound only. Under 16 busy loops on the test host, 20 runs each: pacing 10 of 20 failed before and 0 after, sni 4 of 20 before and 0 after. Mutations (publish stamp off the draw grid; wrong registered name) still fail them. Not verified live (offline test change)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPacingEndToEnd and TestRegistersAndReregisters stable under CPU load, each still fails on a mutation
<!-- AC:END -->
