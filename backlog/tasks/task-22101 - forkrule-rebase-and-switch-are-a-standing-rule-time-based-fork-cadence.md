---
id: TASK-22101
title: 'forkrule: rebase and switch are a standing rule, time-based fork cadence'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T19:00:00Z'
updated_date: '2026-12-08T19:00:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 735000
card: "forkrule"
no_milestone: "process doc"
branch: agent/forkrule
lane: next
verified: U
owns:
  - "docs/process/fork-sync-cadence.md"
evidence: "doc change only; the ops-repo script change (tools/fork-drift.sh) is a local commit on branch forkrule in the ops checkout, tested offline"
result: "fork-sync-cadence.md: rule 1 time-based (every 2 days or when one of our PRs merged, count only a size guard at 400), rule 2 escalation only to the coordinator loop (push only past 4 days), rule 6 rebase and switch are a standing rule (user 2026-12-08), flip at a paired-batch boundary, one sandbox at a time at night with rollback image. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: user rule 2026-12-08, "there is no decision to switch, we need to rebase and switch as a rule". Done when: the cadence doc says so and the drift alert matches.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rules 1, 2 and 6 of docs/process/fork-sync-cadence.md amended
<!-- AC:END -->
