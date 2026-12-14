---
id: TASK-74447
title: 'verifycol: Verify-column sweep tool and daily budget advisory'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T04:20:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 68759000
card: "verifycol"
branch: agent/verify-sweep
lane: next
verified: U
owns:
  - "tools/backlog/verify_sweep.py"
  - "tools/backlog/verify_budget.py"
  - "tools/backlog/test_verify_sweep.py"
  - "docs/process/verify-sweep-2026-12-14.md"
  - "tools/backlog/check.py"
  - "backlog/config.yml"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 verify_sweep.py classifies Verify cards (dry run default, --apply labels only)
- [ ] #2 verify_budget.py prints Verify count and 24h growth, exits 1 on growth from a code branch
- [ ] #3 Tests and the dry-run counts doc
<!-- AC:END -->
