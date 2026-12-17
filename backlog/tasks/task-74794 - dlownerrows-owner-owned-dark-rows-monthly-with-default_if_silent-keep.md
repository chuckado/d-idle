---
id: TASK-74794
title: 'dlownerrows: owner-owned dark rows monthly with default_if_silent keep'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T03:46:00Z'
updated_date: '2026-12-17T06:21:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies:
  - TASK-74793
priority: medium
ordinal: 68944000
card: "dlownerrows"
no_milestone: "dark-launch ledger fix (owner decision 2026-12-16)"
branch: agent/dlownerrows
lane: next
ship: on
evidence: python3 -I tools/darklaunch/test_check.py (OwnerBatch tests), test_expiring.py, test_ledger_cards.py, check.py ok, report.py --monthly lists 3 owner rows
verified: U
result: merged; not verified live (offline tests only)
owns:
  - "tools/darklaunch/"
  - "data/darklaunch/"
  - "docs/process/dark-launch.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-16 part 4 of 4. Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 owner-owned dark rows get default_if_silent: keep; report.py prints them once a month as one batch with a recommendation line and never counts them as overdue; tests
- [x] #2 tools/preflight-local.sh clean
<!-- AC:END -->
