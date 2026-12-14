---
id: TASK-74442
title: 'mqreread: second independent read of the merge-queue change on ops master (Windows gate, FIXRED lane)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T03:23:00Z'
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
owns:
  - "docs/research/merge-queue-reread-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 14 (2026-12-14): the fixes for the first review were reported by their author and never re-read independently. Done when the re-read doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/research/merge-queue-reread-2026-12-14.md says fixed, partly or not fixed for each finding of the first review (B1, H1 to H3, M1 to M4, L1, L2) with file:line and the scenario tried
- [ ] #2 The doc ranks the new issues (Blocker/High/Medium/Low), reports the test runs and concludes SAFE TO KEEP, KEEP WITH FIXES or REVERT
<!-- AC:END -->
