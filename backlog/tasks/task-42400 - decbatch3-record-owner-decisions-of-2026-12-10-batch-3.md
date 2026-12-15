---
id: TASK-42400
title: 'decbatch3: record owner decisions of 2026-12-10 (batch 3)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 742400
card: "decbatch3"
no_milestone: "docs only"
branch: agent/decbatch3
lane: next
verified: U
allow-adr: true
owns:
  - "docs/decisions.md"
evidence: "tools/preflight-local.sh"
result: "Owner decisions of 2026-12-10 added to docs/decisions.md as three one-line records: release split 0.1.8/0.1.9 with the skill-cap reorder, Council and andyarms/durielrow, shipped-closure digest policy (no new ADR; ADR 0037 has no digest rule). The Barbarian kit was already recorded by decbatch2. Docs only, not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner decided these on 2026-12-10; the index must carry them. Done when: each is one dated line in docs/decisions.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 each decision is one dated line with a pointer, no duplicates
<!-- AC:END -->
