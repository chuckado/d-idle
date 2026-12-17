---
id: TASK-67605
title: 'orderproof: regression test that the rig cleanup joins the feed loop'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T22:45:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-67601
priority: medium
ordinal: 67302000
card: "orderproof"
no_milestone: "CI flake fix"
branch: agent/orderproof
lane: next
verified: U
owns:
  - "cmd/d2bot/unlockwire_test.go"
  - "cmd/d2bot/ladder.go"
result: "Proof: TestRigCleanupJoinsFeedLoop holds a feed tick mid-step (feedStep hook); without the Wait join it fails 30/30, with it 0/30; -race clean. A real TempDir-removal race cannot be forced (a late write into a removed dir fails silently), so the test asserts the join. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the orderflake fix was unproven. Done when: a deterministic test fails if the cleanup stops joining the rig loops.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestRigCleanupJoinsFeedLoop fails without the Wait join (30/30) and passes with it (0/30)
<!-- AC:END -->
