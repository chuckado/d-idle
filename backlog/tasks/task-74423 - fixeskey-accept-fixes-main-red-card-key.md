---
id: TASK-74423
title: 'fixeskey: accept fixes: main-red card key'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T00:15:00Z'
updated_date: '2026-12-15T22:30:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 68752000
card: "fixeskey"
branch: agent/fixeskey
lane: next
verified: U
evidence: "merged via queue #3228 (commit bd32ab2, 2026-12-14); not verified live"
owns:
  - "tools/backlog/check.py"
  - "tools/backlog/new_task.py"
  - "tools/backlog/test_check.py"
  - "tools/backlog/test_new_task.py"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
result: "fixes: main-red accepted by check.py (other values rejected), new_task.py --fixes, documented; offline unit tests only, not verified live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 check.py accepts only fixes: main-red; new_task.py --fixes; docs and tests
<!-- AC:END -->
