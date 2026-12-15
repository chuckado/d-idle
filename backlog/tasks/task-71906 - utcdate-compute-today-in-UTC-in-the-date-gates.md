---
id: TASK-71906
title: 'utcdate: compute today in UTC in the date gates'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T03:57:00Z'
updated_date: '2026-12-15T21:14:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 68716000
card: "utcdate"
no_milestone: "small CI fix"
branch: agent/utcdate
lane: next
result: "today is datetime.now(timezone.utc).date() in darklaunch check, docs_hygiene, ownscheck; --today kept; offline tests only, not verified live"
verified: U
evidence: "merged via queue #3058 (commit b9860e1, 2026-12-12); not verified live"
owns:
  - "tools/darklaunch/check.py"
  - "tools/darklaunch/test_check.py"
  - "tools/ci/docs_hygiene.py"
  - "tools/ci/ownscheck.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 date gates use the UTC date; test fails on the old local-date code
<!-- AC:END -->
