---
id: TASK-67301
title: 'videonq: SlowViewer test keeps the nothing-queues assertions'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T21:34:00Z'
updated_date: '2026-12-15T21:08:00Z'
labels:
  - watch
  - chore
milestone: m-19
dependencies: []
priority: medium
ordinal: 64605000
card: "videonq"
branch: agent/videonq
lane: next
verified: U
evidence: "merged via queue #2987 (commit 40b1f52, 2026-12-11); not verified live"
result: "SlowViewer test keeps the driven source and re-adds viewer cap 1 / len<=1 and missed >= in-sent-2. The worker host: 0 of 30 fail idle, 0 of 30 under 40 busy loops; mutants cap 100000 and half-counted misses fail. Offline, not live."
owns:
  - "internal/watch/videofps_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SlowViewer test asserts viewer channel cap 1 / len<=1 and missed >= in-sent-2
<!-- AC:END -->
