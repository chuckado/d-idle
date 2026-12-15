---
id: TASK-42200
title: 'decbatch2: record owner decisions of 2026-12-10 (batch 2)'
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
ordinal: 742200
card: "decbatch2"
no_milestone: "docs only"
branch: agent/decbatch2
lane: next
verified: U
allow-adr: true
owns:
  - "docs/decisions.md"
evidence: "tools/preflight-local.sh"
result: "Four owner decisions of 2026-12-10 (upstream PR policy, Barbarian kit, class-audit lint and per-skill point cap, Acts 3-5 validation order) added to docs/decisions.md as one-line records; the Act 3 to 4 hop was already recorded. Docs only, not verified live."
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
