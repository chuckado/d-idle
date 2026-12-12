---
id: TASK-2048
title: 'pointrules: stat points follow the next wanted item, hold points for an unopened skill, cap by clvl'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 802048
card: "pointrules"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/pointrules
lane: next
owns:
  - "internal/leveler/pointrules.go"
  - "internal/leveler/pointrules_test.go"
exclusive: []
contracts: []
result: "Closed by owner popup 2026-12-12: criterion 1 already met on main by the allocator in internal/points; not verified live."
evidence: "internal/points/autoalloc_test.go:234, autoalloc.go:443, legal.go:120, autoalloc_test.go:478, sheet.go:242"
verified: offline
closed_by: owner popup 2026-12-12
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: jcageman's allocator holds points for a skill that is not open, caps a skill at clvl minus required level plus 1, spends only the single prerequisite point, and spends stats to base, then to the next wanted item's requirement, then the rest stat (prior art doc 3.6). Done when: the same rules exist as a pure function over our plan data and the leveler can call it, with tests for two builds. Also needed by the respec at clvl 19 that docs/leveler.md records as not implemented.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Pure allocator with tests for hold, cap, prerequisite and gear requirement
- [ ] #2 Two builds
- [ ] #3 Respec use noted in the result
<!-- AC:END -->
