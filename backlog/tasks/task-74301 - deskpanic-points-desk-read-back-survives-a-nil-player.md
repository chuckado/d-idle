---
id: TASK-74301
title: 'deskpanic: points desk read-back survives a nil player'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T05:13:00Z'
updated_date: '2026-12-15T21:16:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 68717000
card: "deskpanic"
result: "Desk.fresh skips nil read-backs and errors if none arrives (no panic in SpendStat/SpendSkill); test fails on old code. Not verified live."
no_milestone: "bug fix from the nightly recert"
branch: agent/deskpanic
lane: next
ship: on
evidence: no panic in desk.go SpendStat in bot logs
verified: U
owns:
  - "internal/points/desk.go"
  - "internal/points/points_test.go"
  - "internal/points/autoalloc.go"
  - "internal/points/legal.go"
  - "internal/points/readback_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Seed 6111 panicked at desk.go:208: Fresh returned (nil,nil) while the game was relaunching.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SpendStat/SpendSkill read-back with a nil player returns an error instead of panicking
- [x] #2 unit test fails on old code, passes now
<!-- AC:END -->
