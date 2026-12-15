---
id: TASK-62617
title: 'ownercheck2: owner checklist quotes the current drill paste block'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T18:13:00Z'
updated_date: '2026-12-15T21:03:00Z'
labels:
  - docs
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 62606000
card: "ownercheck2"
branch: agent/ownercheck2
lane: next
verified: U
evidence: "merged via queue #2951 (commit f4d2d4e, 2026-12-11); not verified live"
owns:
  - "docs/process/cut-0.1.7-owner-checklist-2026-12-11.md"
exclusive: []
contracts: []
result: "Owner checklist step 4 now quotes the current paste block from update-drill-neo.md byte for byte (diffed: identical); final echo is the stderr form inside the group. Surrounding text unchanged. Text check only, not run on the Neo."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the checklist quoted the pre-drillfix block (62613). Done when: the quoted block is the current one and the wording is true.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Quoted paste block in the owner checklist equals the block in docs/process/update-drill-neo.md byte for byte
- [x] #2 The checklist final echo goes to stderr inside the group (>&2 form)
<!-- AC:END -->
