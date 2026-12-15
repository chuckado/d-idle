---
id: TASK-74561
title: 'msgrule: lanes/MESSAGING.md says the coordinator answers every lane report'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T15:44:00Z'
updated_date: '2026-12-15T22:41:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 68829000
card: "msgrule"
no_milestone: "owner rule 2026-12-15"
branch: agent/msgrule
lane: next
verified: U
evidence: "merged via queue #3341 (commit 6ec362b, 2026-12-15); not verified live"
result: "Text only: lanes/MESSAGING.md now has the coordinator answer-every-report rule, the follow-up rule and the nudge line. Nothing to verify live."
owns:
  - "lanes/MESSAGING.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner 2026-12-15: the coordinator must always respond to the lane session; today the file says only that it replies with the queue id. Done when the box holds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lanes/MESSAGING.md says the coordinator answers EVERY lane report by message in the same turn it acts (what it did, queue id, tip checked, what merged since, answers to open questions), sends a short follow-up when the queued branch merges or fails, and that a lead can rely on that instead of polling the queue
<!-- AC:END -->
