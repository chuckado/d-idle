---
id: TASK-74600
title: >-
  officiallabel: docs/official-rows.md says official.label is blank by design
  for non-official rows
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T14:12:00Z'
updated_date: '2026-12-16T14:21:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: low
ordinal: 68854000
card: "officiallabel"
no_milestone: "docs follow-up of runlabelblank"
branch: agent/officiallabel
lane: next
verified: U
owns:
  - "docs/official-rows.md"
exclusive: []
contracts: []
result: "docs/official-rows.md now says official.label is blank by design for non-official rows and the real label is the ledger run_label; docs only, not verified live"
evidence: "read cmd/d2scenario/official.go finishOfficial (commit eafe548ab, merge #3378)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: runlabelblank (#3378) made the blank label deliberate; the doc still reads as if every row has a label. Done when the doc matches the code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/official-rows.md states official.label is blank by design for non-official rows and that the real label is the ledger run_label (check the code that sets it before writing)
<!-- AC:END -->
