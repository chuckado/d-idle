---
id: TASK-1607
title: 'potionstock: Akara potion stock by clvl, verdict'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T04:24:00Z'
updated_date: '2026-12-04T05:06:00Z'
labels:
  - docs
  - research
milestone: m-15
dependencies: []
priority: medium
ordinal: 731000
card: "potionstock"
branch: agent/potionstock
lane: next
evidence: docs/research/akara-potion-stock-2026-12-03.md
verified: offline
result: "Akara stocks only Minor (hp1/mp1) at every clvl and difficulty (Misc.txt vendor Min/Max, read with cmd/mpqcat); the reader and pickPotion are right; true game stock, so no code fix, proposal in the doc. Not verified live at clvl 15."
owns:
  - "docs/research/akara-potion-stock-2026-12-03.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: town-thrash analysis could not say what Akara stocks at clvl 15. Done when: tier table, cause and proposal are in the research doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tier table by clvl from the game tables
- [x] #2 Cause: reader/choice versus true game stock
<!-- AC:END -->
