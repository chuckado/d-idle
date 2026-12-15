---
id: TASK-74318
title: 'tapflake: tap FPS-cap test on a fake clock'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T15:23:00Z'
updated_date: '2026-12-15T21:17:00Z'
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
evidence: "merged via queue #3092 (commit 3318061, 2026-12-12); not verified live"
owns:
  - "internal/watch/tapcapture.go"
  - "internal/watch/tapcapture_test.go"
exclusive: []
contracts: []
result: "TapCapture FPS cap reads a tapNow hook; test steps a fake clock in lockstep (exactly one clock read per part). Passes -count=100 and -cpu 1,2,8 -count=30 on the worker host; fails with the cap broken. Not live (no game needed)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cap test uses an injected clock, no wall-clock assertion
- [x] #2 passes -count=100 and -cpu 1,2,8 on the worker host; fails when the cap loop is broken
<!-- AC:END -->
