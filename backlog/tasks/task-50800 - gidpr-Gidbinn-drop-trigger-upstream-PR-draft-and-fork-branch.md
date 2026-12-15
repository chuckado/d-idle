---
id: TASK-50800
title: 'gidpr: Gidbinn drop trigger, upstream PR draft and fork branch'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T23:59:00Z'
updated_date: '2026-12-15T20:48:00Z'
labels:
  - docs
  - upstream-pr
dependencies: []
priority: medium
ordinal: 25639000
card: "gidpr"
no_milestone: "single upstream PR draft"
branch: agent/gidpr
lane: next
verified: U
evidence: "merged via queue #2823 (commit 1eb7351, 2026-12-11); verified live"
owns:
  - "docs/upstream/drafts/gidbinn-drop-trigger.md"
  - "docs/research/gidpr-gidbinn-verdict-2026-12-10.md"
exclusive:
  - "fork-branch:didle/gidbinn-pr"
  - "upstream-pr:gidbinn-drop"
contracts: []
result: "Deviation real (V run both sides): 5 of 36 rows differ before, 0 after; fork branch didle/gidbinn-pr 282ba4aef (private remote only); draft and verdict written; not posted, awaiting independent verifier. Verified live: no (emulator and unit test only)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp78 D1 (the Gidbinn drops from the first flagged death in game.exe, only from the leader in d2d). Done when: fork branch with a test that fails before and passes after, a local draft, a verdict doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fork branch didle/gidbinn-pr: one commit on upstream main, test fails before (5 of 36), passes after
- [x] #2 Draft docs/upstream/drafts/gidbinn-drop-trigger.md with the differential table, and the verdict doc
<!-- AC:END -->
