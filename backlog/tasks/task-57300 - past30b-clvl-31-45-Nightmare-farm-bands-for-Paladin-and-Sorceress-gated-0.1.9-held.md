---
id: TASK-57300
title: 'past30b: clvl 31-45 Nightmare farm bands for Paladin and Sorceress, gated (0.1.9, held)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T05:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-54701
priority: medium
ordinal: 36905000
card: "past30b"
no_milestone: "0.1.9 held, never queue before the 0.1.8 cut"
branch: agent/land019-p7
lane: later
verified: U
evidence: "merged via queue #3161 (commit 0f60479, 2026-12-13); not verified live"
result: "Two gated Nightmare rows (clvl 38-44 nominal, 38-43 effective) for the one-class families sorceress and paladin, fail closed to the shipped rows; ApplyFarmBand keeps the shipped rows when all bands are gated. Normal rows and the Act 2/3 rows stay disabled (doc). Floors are DISPLAYED (-10 fire/cold/lightning, poison -40; gates.displayed, negatives allowed; zero minima no longer fail negative readings). Hash 13db9790fd1e (was bfaf8094fdc6). Not verified live."
owns:
  - "internal/plandata/farmband.json"
  - "internal/plandata/farmband.go"
  - "internal/plandata/farmband_gates_test.go"
  - "internal/bot/plan_farmband.go"
  - "internal/bot/plan_farmband_nm_test.go"
  - "docs/research/farmband-past30b-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Data for the farmgates schema: see docs/research/farmband-past30b-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gated Nightmare rows for Paladin and Sorceress only, no drop needed
- [x] #2 tests at clvl 31/36/41/44 meeting and not meeting the gates, red on the base
- [x] #3 d2d-style displayed snapshot test (raw 30 + penalty -40 = -10 meets, -11 misses, poison -41 misses), red on the raw 30 floors
<!-- AC:END -->
