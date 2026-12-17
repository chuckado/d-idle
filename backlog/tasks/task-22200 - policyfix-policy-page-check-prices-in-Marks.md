---
id: TASK-22200
title: 'policyfix: policycheck expects Marks, not points, in the locked-option price'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T19:00:00Z'
updated_date: '2026-12-08T19:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 735000
card: "policyfix"
no_milestone: "follows the Marks rename"
branch: agent/policyfix
lane: next
verified: offline
owns:
  - "tools/uishots/policycheck.py"
  - "backlog/tasks/task-22200 - policyfix-policy-page-check-prices-in-Marks.md"
evidence: "on origin/main 3e7db36db policycheck failed 'locked option without a price' (page text 'Costs 120 Marks'); after the fix both widths ok"
result: "policycheck.py price regex now matches 'N Marks' (the page was right, the check still said points after the Marks rename). Verified headless on the worker host, sorceress fixture."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Marks rename left the policy page check looking for 'N points'. Done when: policycheck passes on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 policycheck passes at 390 and 1280 px on the sorceress fixture
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
