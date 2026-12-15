---
id: TASK-74485
title: 'laneimports: Go import-rule test with today''s violations as a ratchet'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T19:46:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies:
  - TASK-74484
  - TASK-74477
priority: low
ordinal: 68785000
card: "laneimports"
branch: agent/laneimports
lane: later
verified: U
owns:
  - "tools/lanes/imports_test.go"
  - "tools/lanes/imports-allow.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the layering core < bot < api holds for all but 10 import edges today; a test keeps it from getting worse while lanes are carved. Placeholder for lane 2. ENTRY CRITERIA (do not start before all hold): the ui pilot record (card uipilot) says go; the manifest is on main (lanemanifest). Step: a Go test that runs go list, maps packages to lanes from tools/lanes/lanes.tsv and fails on an internal/ import that the allowed table forbids unless it is in imports-allow.txt (the 10 edges of the proposal); an allow line that no longer matches also fails, so the list only shrinks. Standard library only. Rollback: git revert of the merge commit; nothing else depends on it. Green checks: go test -count=1 ./tools/lanes; tools/ci/check.sh.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The test passes on main with exactly the allow-listed edges
- [ ] #2 Adding an import of internal/watch to a core package makes it fail and name both packages
- [ ] #3 A stale allow line fails the test
<!-- AC:END -->
