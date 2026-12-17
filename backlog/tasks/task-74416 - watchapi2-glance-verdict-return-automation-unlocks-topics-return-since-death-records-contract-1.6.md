---
id: TASK-74416
title: >-
  watchapi2: glance verdict, return/automation/unlocks topics, return since,
  death records (contract 1.6)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T23:42:00Z'
updated_date: '2026-12-15T22:29:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 68750000
card: "watchapi2"
no_milestone: "additive watch API follow-up for the UI agents"
branch: agent/watchapi2
lane: next
verified: U
evidence: "merged via queue #3219 (commit eeec7f5, 2026-12-13); not verified live"
result: "Contract 1.6, additive: glance verdict+verdictReason, topics return/automation/unlocks, /api/return since=<seconds> (never a look) and deathRecords[]. Offline tests only, not verified live."
owns:
  - "internal/watch/watchapi2.go"
  - "internal/watch/watchapi2_test.go"
  - "internal/watch/glance.go"
  - "internal/watch/returnscreen.go"
  - "internal/watch/hub.go"
  - "internal/watch/funwire.go"
  - "internal/watch/serve.go"
  - "internal/watch/views.go"
  - "internal/watch/apiadd_test.go"
  - "internal/watch/events_resume_test.go"
  - "internal/watch/testdata/**"
  - "docs/contracts/watch-api/vq.md"
exclusive: []
contracts:
  - "docs/contracts/watch-api/vq.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 glance verdict and verdictReason
- [x] #2 topics return, automation, unlocks
- [x] #3 api/return since window never a look, deathRecords
<!-- AC:END -->
