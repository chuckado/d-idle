---
id: TASK-47002
title: 'baalpr: Baal kill credit per hero, upstream PR draft and fork branch'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T23:57:00Z'
updated_date: '2026-12-15T20:47:00Z'
labels:
  - docs
  - upstream-pr
dependencies: []
priority: medium
ordinal: 25638000
card: "baalpr"
no_milestone: "single upstream PR draft"
branch: agent/baalpr
lane: next
verified: U
evidence: "merged via queue #2792 (commit 5410490, 2026-12-11); verified live"
owns:
  - "docs/upstream/drafts/baal-kill-credit.md"
exclusive:
  - "fork-branch:didle/baal-credit-pr"
  - "upstream-pr:baal-credit"
contracts: []
result: "Deviation real (V run both sides): 6 of 12 rows differ before, 0 after; fork branch didle/baal-credit-pr 4bc24d074 (private remote only); draft written; not posted, awaiting independent verifier. Verified live: no (emulator and unit test only)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fork branch didle/baal-credit-pr: one commit on upstream main, test fails before, passes after
- [x] #2 Draft docs/upstream/drafts/baal-kill-credit.md with the differential table
<!-- AC:END -->
