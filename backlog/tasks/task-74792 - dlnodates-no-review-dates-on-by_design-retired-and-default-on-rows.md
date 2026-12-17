---
id: TASK-74792
title: 'dlnodates: no review dates on by_design, retired and default-on rows'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-17T03:46:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 68942000
card: "dlnodates"
no_milestone: "dark-launch ledger fix (owner decision 2026-12-16)"
branch: agent/dlnodates
lane: next
ship: on
result: merged; not verified live, nothing to verify
evidence: python3 -I tools/darklaunch/{check,test_check,test_expiring,test_ledger_cards,report}.py all ok; 56 rows lost review_by in the data commit
verified: U
owns:
  - "tools/darklaunch/"
  - "data/darklaunch/"
  - "docs/process/dark-launch.md"
exclusive: []
contracts: []
updated_date: '2026-12-17 04:21'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-16 part 1 of 4 (order 1, 2, 4, 3). Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 check.py and report.py ignore review_by on by_design, retired and default-on rows (no past count); the field stays optional; review_by removed from existing rows of those statuses in one data commit; test_check.py accepts rows with and without it; docs/process/dark-launch.md gets a '> status:' banner (old user directive 2026-11-26/27 stays the source; this decision supersedes only the review mechanics)
- [x] #2 tools/preflight-local.sh clean
<!-- AC:END -->
