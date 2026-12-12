---
id: TASK-74318
title: 'tapflake: tap FPS-cap test on a fake clock'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T15:23:00Z'
labels:
  - watch
  - bug
dependencies: []
priority: medium
ordinal: 68720000
card: "tapflake"
no_milestone: "test flake fix"
branch: agent/tapflake
lane: next
verified: U
owns:
  - "internal/watch/tapcapture.go"
  - "internal/watch/tapcapture_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 cap test uses an injected clock, no wall-clock assertion
- [ ] #2 passes -count=100 and -cpu 1,2,8 on the worker host; fails when the cap loop is broken
<!-- AC:END -->
