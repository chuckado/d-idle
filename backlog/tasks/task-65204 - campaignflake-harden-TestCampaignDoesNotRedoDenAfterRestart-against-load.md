---
id: TASK-65204
title: 'campaignflake: harden TestCampaignDoesNotRedoDenAfterRestart against load'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T18:56:00Z'
updated_date: '2026-12-15T21:04:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 64601000
card: "campaignflake"
no_milestone: "test-only flake fix"
branch: agent/campaignflake
lane: next
verified: U
evidence: "merged via queue #2960 (commit 7b3d2ce, 2026-12-11); not verified live"
owns:
  - "internal/bot/task_test.go"
exclusive: []
contracts: []
result: "Load flake, not order dependence: a fixed 150 ms sleep raced the first campaign tick (failed about 97 of 100 runs on a loaded Tower, 0 of 100 after the fix). Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 test waits for the Den report instead of a fixed sleep
<!-- AC:END -->
