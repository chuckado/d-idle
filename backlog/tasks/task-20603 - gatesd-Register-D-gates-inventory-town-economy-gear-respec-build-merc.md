---
id: TASK-20603
title: 'gatesd: Register D gates inventory (town, economy, gear, respec, skill and stat allocation, merc, meta)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T15:00:00Z'
updated_date: '2026-12-08T15:00:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 738000
card: "gatesd"
no_milestone: "user directive 2026-12-08 gate re-evaluation"
branch: agent/gatesD
lane: next
verified: U
owns:
  - "docs/research/gates-D-town-economy-build-2026-12-08.md"
evidence: "read-only inventory of internal/leveler, internal/town, internal/merc, internal/repair, internal/supply, data/unlocks, data/vault, docs/knobs.md, three contracts; no run, no game"
result: "docs/research/gates-D-town-economy-build-2026-12-08.md: 54 gate rows with where, value, effect, origin (V/S/U), evidence, first-guess verdict and falsifier; prior-art column empty by instruction. Not verified live; verdicts are first guesses."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: user directive 2026-12-08, re-evaluate every progression gate and trust prior art until a measured failure proves one false. Done when: Register D rows exist with origin and a falsifier each.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 every gate in the D scope has a row with where, value, effect, origin tag, evidence, verdict and falsifier
- [x] #2 the prior-art equivalent column is left empty for the parallel readers
<!-- AC:END -->
