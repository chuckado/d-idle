---
id: TASK-20300
title: 'gatesA: Register A gate inventory (roads, campaign, leveler, quest order)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T16:00:00Z'
updated_date: '2026-12-08T16:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 735000
card: "gatesA"
no_milestone: "user directive 2026-12-08: re-evaluate all progression gates"
branch: agent/gatesA
lane: next
verified: U
owns:
  - "docs/research/gates-A-roads-campaign-2026-12-08.md"
evidence: "docs only; every row tagged V/S/U with file:line, commit or probe doc"
result: "docs/research/gates-A-roads-campaign-2026-12-08.md: 47 gate ids (38 own, 9 xref), 18 origin U with no evidence, 10 origin V, five most suspicious named, verdict and proof test per row. Not verified live: read-only inventory, no run launched."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: user directive 2026-12-08, inventory every progression gate in the roads, campaign, leveler and quest-order area before comparing to prior art. Done when: the research doc lists each gate with origin, evidence and verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One row per gate with where, value, effect, origin, evidence, verdict and proof test
- [x] #2 Summary with counts and the five most suspicious gates
<!-- AC:END -->
