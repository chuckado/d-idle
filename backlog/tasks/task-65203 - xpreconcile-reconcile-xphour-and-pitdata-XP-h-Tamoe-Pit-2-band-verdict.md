---
id: TASK-65203
title: 'xpreconcile: reconcile xphour and pitdata XP/h, Tamoe/Pit 2 band verdict'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T18:52:00Z'
updated_date: '2026-12-15T21:04:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 64601000
card: "xpreconcile"
branch: agent/xpreconcile
lane: next
verified: U
evidence: "merged via queue #2959 (commit b0e7716, 2026-12-11); not verified live"
result: "docs/sme/xp-reconcile-2026-12-11.md: no number conflict (gap applied in both); DOC-A baseline compared model vs measured rate; Tamoe is road-guarded so the held row fails when the road guard closes; recommend clvl 14-16. Docs only, not verified live."
owns:
  - "docs/sme/xp-reconcile-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 recomputed XP/h table clvl 13-18 with V/ESTIMATE tags
- [x] #2 recommendation on the held tamoe_pit2_late row
<!-- AC:END -->
