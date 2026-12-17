---
id: TASK-74350
title: 'land019docs: watch-api lists the quest_gaveup Needs-you kind'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T00:59:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - docs
  - chore
  - lane-api
dependencies: []
priority: medium
ordinal: 68732000
card: "land019docs"
no_milestone: "0.1.9 stack landing (land019, owner go 2026-12-12)"
branch: agent/land019-p2
lane: next
verified: U
evidence: "merged via queue #3152 (commit 2785bcf, 2026-12-13); not verified live"
owns:
  - "docs/watch-api.md"
exclusive: []
contracts: []
result: "docs/watch-api.md lists quest_gaveup; internal/watch TestDocNeedsKinds fails without the row (stack019 step 15 found it red). Package tests green locally at nice 19 on the worker host; offline only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 piece tests green on the worker host
<!-- AC:END -->
