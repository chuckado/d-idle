---
id: TASK-74442
title: >-
  mqreread: second independent read of the merge-queue change on ops master
  (Windows gate, FIXRED lane)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T03:23:00Z'
updated_date: '2026-12-15T22:33:00Z'
labels:
  - docs
  - research
dependencies: []
priority: high
ordinal: 68758000
card: "mqreread"
no_milestone: "one-off review document of an ops-repo change"
branch: agent/mqreread
lane: next
verified: U
evidence: "merged via queue #3250 (commit 26d08fa, 2026-12-14); verified live"
owns:
  - "docs/research/merge-queue-reread-2026-12-14.md"
exclusive: []
contracts: []
result: "Re-read doc written: verdict KEEP WITH FIXES. B1 fixed; H1, H3, L2 partly; M4 not fixed (accepted). New: two High (one-per-red skipped on the exit-5 path; forgeable owner token with no deny rule), six Medium, one Low. Branch tests run unchanged in a scratch copy (19 and 70 pass); probe findings observed with the fake queue fixtures, the rest from reading; one warm gate run measured (12.1 s), cold compile not measured; no live FIXRED merge, nothing verified live. Not build-specific."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 14 (2026-12-14): the fixes for the first review were reported by their author and never re-read independently. Done when the re-read doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/merge-queue-reread-2026-12-14.md says fixed, partly or not fixed for each finding of the first review (B1, H1 to H3, M1 to M4, L1, L2) with file:line and the scenario tried
- [x] #2 The doc ranks the new issues (Blocker/High/Medium/Low), reports the test runs and concludes SAFE TO KEEP, KEEP WITH FIXES or REVERT
<!-- AC:END -->
