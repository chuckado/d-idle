---
id: TASK-74447
title: 'verifycol: Verify-column sweep tool and daily budget advisory'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T04:20:00Z'
updated_date: '2026-12-14T05:03:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 68759000
card: "verifycol"
result: "verify_sweep.py (dry run default) and verify_budget.py (advisory) with tests and a counts doc; dry run on the real backlog: 427 Verify = 50 unverified-live, 52 verified live, 134 docs-only, 191 merged-not-verified; --apply not run; not verified live (tooling, offline tests)."
evidence: "python3 -I tools/backlog/test_verify_sweep.py, dry run counts in docs/process/verify-sweep-2026-12-14.md"
branch: agent/verify-sweep
lane: next
verified: offline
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
- [x] #1 verify_sweep.py classifies Verify cards (dry run default, --apply labels only)
- [x] #2 verify_budget.py prints Verify count and 24h growth, exits 1 on growth from a code branch
- [x] #3 Tests and the dry-run counts doc
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
