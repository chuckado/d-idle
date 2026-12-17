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
verified: "offline"
evidence: "go vet ./internal/watch; go test -p 1 -count=1 -run 'TestGlanceVerdict|TestDeathRecords|TestReturnSince|TestAutomationAndReturn|TestAwayLogLen' ./internal/watch: ok"
result: "2026-12-17 offline check from main (worktree api-verify-b2): TestGlanceVerdict, TestAutomationAndReturnTopics, TestReturnSinceIsNoLook, TestDeathRecords and TestAwayLogLen pass; docs/contracts/watch-api/vq.md has the 'Contract 1.6 (additive)' section. Not verified live."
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
