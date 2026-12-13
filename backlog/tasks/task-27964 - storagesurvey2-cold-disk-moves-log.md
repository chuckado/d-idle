---
id: TASK-27964
title: 'storagesurvey2: log of the moves to the cold disk'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T18:00:00Z'
updated_date: '2026-12-10T18:00:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 27964000
card: "storagesurvey2"
no_milestone: "coordinator brief 2026-12-10"
branch: agent/storagesurvey2
lane: next
owns:
  - "docs/research/lab-storage-cleanup-log-2026-12-10.md"
exclusive: []
result: "Closed by owner chat 'all of them' 2026-12-12 (all criteria evidenced on main): Appended section 7 to the cleanup log: every move of cold data to the cold disk, copy verified by file size before the source was deleted, stubs left at the old paths. Not verified live beyond the shell run."
contracts: []
evidence: "docs/research/lab-storage-cleanup-log-2026-12-10.md (740 lines, sections at lines 17,22,90,98); merge 015ea2ea4 'Merge agent/storagesurvey2'"
verified: offline
closed_by: owner 2026-12-12 chat 'all of them'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner approved moving cold lab data to the cold disk. Done when: the log lists every move.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the cleanup log lists each move with source, destination, files and GB
<!-- AC:END -->
