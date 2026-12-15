---
id: TASK-74520
title: 'uiwirecheck-empty: empty ui/tools/wirecheck_known.txt'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T02:40:00Z'
updated_date: '2026-12-15T22:40:00Z'
labels:
  - watch
  - chore
  - lane-ui
milestone: m-10
dependencies:
  - TASK-74519
priority: medium
ordinal: 68805000
card: "uiwirecheck-empty"
branch: agent/uiwirecheck-empty
lane: next
verified: U
evidence: "merged via queue #3331 (commit c676950, 2026-12-15); not verified live"
partial: true
partial_reason: "card created ahead of the work; not started"
result: "not started: card created ahead of the work"
owns:
  - "ui/tools/wirecheck_known.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: once wirepin2 has pinned the 239 gap paths in the shape goldens, the ratchet file has nothing left to hold. Step: empty ui/tools/wirecheck_known.txt, nothing else. Rollback: git revert of the merge commit. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/tools/wirecheck_known.txt has no entries (header comment kept)
- [x] #2 python3 -I ui/tools/wirecheck.py exits 0 with no stale WARN, and python3 -I ui/tools/test_wirecheck.py passes
<!-- AC:END -->
