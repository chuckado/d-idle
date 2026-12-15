---
id: TASK-13000
title: 'decisions1207: record owner decisions of 2026-12-07'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-07T17:00:00Z'
updated_date: '2026-12-07T17:00:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 735000
card: "decisions1207"
no_milestone: "docs only"
branch: agent/decisions1207
lane: next
verified: U
allow-adr: true
owns:
  - "docs/decisions.md"
evidence: "tools/preflight-local.sh"
result: "Eight owner decisions of 2026-12-07 added to docs/decisions.md as one-line records (kills, imbue/socket UI, quest verbs, quest board gates, reward never blocks healing feed line, UI order, daily report, nav). Skipped as present: repair automatic, run labels, ADR 0035 index. Docs only, not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner decided these on 2026-12-07; the index must carry them. Done when: each is one dated line in docs/decisions.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 each decision is one dated line with a pointer, no duplicates
<!-- AC:END -->
