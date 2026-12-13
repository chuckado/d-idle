---
id: TASK-27963
title: 'storagesurvey: the lab host storage survey and safe cleanup'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T17:00:00Z'
updated_date: '2026-12-10T17:00:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 27963000
card: "storagesurvey"
no_milestone: "coordinator brief 2026-12-10"
branch: agent/storagesurvey
lane: next
owns:
  - "docs/research/lab-storage-survey-2026-12-10.md"
  - "docs/research/lab-storage-cleanup-log-2026-12-10.md"
exclusive: []
result: "Closed by owner chat 'all of them' 2026-12-12 (all criteria evidenced on main): Read-only survey of the d.idle lab storage on the lab host (sizes, ages, keep or candidate) plus a log of the safe categories the owner approved and the GB freed. Docs only, not verified live beyond the shell commands in the doc."
contracts: []
evidence: "docs/research/lab-storage-survey-2026-12-10.md (253 lines, sections at lines 5,12,29,111); docs/research/lab-storage-cleanup-log-2026-12-10.md (740 lines, sections at lines 17,22,90,98); merge cec080391 'Merge agent/storagesurvey'"
verified: offline
closed_by: owner 2026-12-12 chat 'all of them'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the root disk was 97 percent full; the owner approved a cleanup. Done when: the survey and the removal log exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 survey doc has a table per area with keep or candidate and exact commands as text
- [x] #2 cleanup log lists every removal with path and size
<!-- AC:END -->
