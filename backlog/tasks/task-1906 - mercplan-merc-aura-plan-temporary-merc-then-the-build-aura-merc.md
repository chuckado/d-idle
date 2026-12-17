---
id: TASK-1906
title: 'mercplan: merc aura plan: temporary merc, then the build aura merc (SoloLeveling idea)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 765000
card: "mercplan"
no_milestone: "follows sololeveling research"
branch: agent/respecmerc
lane: later
verified: offline
evidence: "merged via queue #2230 (commit 6fe75c7, 2026-12-05); not verified live"
result: "pure AuraPlan with data table (Prayer temporary below 10000 gold in Normal, wanted aura per role at Nightmare, swap at 100000 gold, strip list); no class literal, role from class traits, unknown class errors; NOT wired: policy.go hire rules unchanged (they put Defiance first in Normal); offline only, not verified live; wiring is card 2231"
owns:
  - "internal/merc/auraplan.go"
  - "internal/merc/auraplan_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling hires a Prayer merc in Normal as a temporary and the build aura merc at the Nightmare hire, stripping the old merc gear first, with gold floors 10 000 and 100 000 (Functions/Mercenary.js lines 51-130). Done when: a pure plan says keep, hire temp, replace or wait from gold, difficulty and the merc aura, and lists the gear to take off. Effect is Nightmare survival, not the Normal 30 gates.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 plan function pure, aura names from data
- [x] #2 keep, hire temp, replace and wait each covered
- [x] #3 replace lists the gear to remove
<!-- AC:END -->
