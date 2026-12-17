---
id: TASK-74793
title: 'dlreviewafter: review_after trigger for dark rows that need an earned run'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-17T03:46:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies:
  - TASK-74792
priority: medium
ordinal: 68943000
card: "dlreviewafter"
no_milestone: "dark-launch ledger fix (owner decision 2026-12-16)"
branch: agent/dlreviewafter
lane: next
ship: on
evidence: python3 -I tools/darklaunch/test_check.py and tools/darklaunch/check.py ok
verified: U
owns:
  - "tools/darklaunch/"
  - "data/darklaunch/"
  - "docs/process/dark-launch.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-16 part 2 of 4. No new daemon: hook into report.py. Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 new optional review_after field (event name or ISO date); the checker warns only after the event happened; for those rows the 3-day rule becomes review_by or review_after required; events defined in docs/process/dark-launch.md (earned-night = the night dir of andyrecert with an Earned label); report.py lists dark rows judgeable now; tests
- [ ] #2 tools/preflight-local.sh clean
<!-- AC:END -->
