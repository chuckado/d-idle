---
id: TASK-2467
title: 'ownsrename: ownscheck accepts a renamed own card file'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T12:00:00Z'
updated_date: '2026-12-06T12:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
dependencies: []
priority: medium
ordinal: 735000
card: "ownsrename"
no_milestone: "tooling fix"
branch: agent/ownsrename
lane: next
verified: U
owns:
  - "tools/ci/ownscheck.py"
  - "tools/ci/test_ownscheck.py"
evidence: "python3 -I tools/ci/test_ownscheck.py: 15 tests ok; the rename test fails on the old ownscheck.py"
result: "ownscheck treats the old path of a renamed own card file (card key in the merge base is one of the branch's cards) as the card's own file, so renaming a card no longer needs --no-verify. Test for a low-similarity card rename and for removing another card (still fails). Offline tooling, nothing live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the pre-commit ownscheck rejected a commit that renames a backlog card file (old path seen as outside owns), forcing --no-verify. Done when: the old path of an own card's rename passes and other card removals still fail.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ownscheck accepts both sides of a rename of the branch's own card file
- [x] #2 test covers the rename and a foreign card removal
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
