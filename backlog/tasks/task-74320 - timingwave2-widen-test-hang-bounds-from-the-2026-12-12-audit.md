---
id: TASK-74320
title: 'timingwave2: widen test hang bounds from the 2026-12-12 audit'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T16:05:00Z'
updated_date: '2026-12-15T21:18:00Z'
labels:
  - bot
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 68722000
card: "timingwave2"
branch: agent/timingwave2
lane: next
verified: U
evidence: "merged via queue #3110 (commit 7caf2e7, 2026-12-12); not verified live"
result: "hang bounds widened in 7 test files (vault ratio vs control; boardmode negative settles left); count=20 passes on the worker host; vault mutation fails; not live"
owns:
  - "internal/watch/vaultapi_test.go"
  - "internal/nav/fixemptyplan_test.go"
  - "internal/viewport/viewport_test.go"
  - "cmd/d2bot/bus_test.go"
  - "cmd/d2bot/startrun_test.go"
  - "cmd/d2bot/d2dbackend_test.go"
  - "cmd/d2bot/etherwire_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hang bounds widened, no assertion loosened
- [x] #2 count=20 passes and mutation fails
<!-- AC:END -->
