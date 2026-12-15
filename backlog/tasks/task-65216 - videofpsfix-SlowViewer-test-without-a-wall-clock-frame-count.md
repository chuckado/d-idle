---
id: TASK-65216
title: 'videofpsfix: SlowViewer test without a wall-clock frame count'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T20:49:00Z'
updated_date: '2026-12-15T21:07:00Z'
labels:
  - watch
  - chore
milestone: m-19
dependencies: []
priority: medium
ordinal: 64604000
card: "videofpsfix"
branch: agent/videofpsfix
lane: next
verified: U
evidence: "merged via queue #2978 (commit 95f8572, 2026-12-11); not verified live"
result: "SlowViewer test now drives the source and needs every frame taken (10 s upper-bound only). Under 40 busy loops on the build host: old 11 of 20 fail, new 0 of 20; mutant with blocking send still fails. Offline, not live."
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
- [x] #1 SlowViewer test drives the source and asserts every frame is taken, no wall-clock count
<!-- AC:END -->
