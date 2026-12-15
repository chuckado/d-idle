---
id: TASK-48200
title: 'qtriage: triage the old FAILED merge queue entries'
status: Done
assignee:
  - live-agent
created_date: '2026-12-11T00:40:00Z'
updated_date: '2026-12-11T00:40:00Z'
labels:
  - docs
  - research
dependencies: []
priority: low
ordinal: 709000
card: "qtriage"
no_milestone: "housekeeping triage, not an initiative"
branch: agent/qtriage
lane: now
owns:
  - "docs/process/queue-failed-triage-2026-12-10.md"
exclusive: []
contracts: []
result: "docs/process/queue-failed-triage-2026-12-10.md: per failed entry (1767, 1895, 1898, 1971, 1973, 2352, 2673, 2684) branch, reason, whether the work is on main by another route, and a drop/re-queue recommendation; TestPotionWantNormalManaHeavyColumns passes on origin/main. Read-only on the queue, docs only. Not verified live."
evidence: "commands in the doc"
verified: offline
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Read-only triage of failed queue entries; nothing dropped or retried. Consumer: the coordinator.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every failed entry has branch, reason, other-route check and a recommendation
- [x] #2 The potion test status on origin/main is stated from a run
<!-- AC:END -->
