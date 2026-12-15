---
id: TASK-74527
title: 'adr0044idx: add the 0044 line to docs/adr/README.md'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T03:57:00Z'
updated_date: '2026-12-15T03:59:00Z'
labels:
  - docs
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 68808000
allow-adr: true
card: "adr0044idx"
branch: agent/board-20261214c
lane: next
result: "Verified offline, not live. docs/adr/README.md now lists 0044 after 0043; allow-adr set by the coordinator at the owner's go."
evidence: tools/preflight-local.sh clean; README lists 0044
verified: U
owns:
  - "docs/adr/README.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ADR 0044 exists but is missing from the index. Owner decided it 2026-12-14 (lanes). Done when the line is there.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/adr/README.md has a 0044 line after 0043
<!-- AC:END -->
