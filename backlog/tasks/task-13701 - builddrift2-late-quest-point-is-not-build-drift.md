---
id: TASK-13701
title: 'builddrift2: a late quest point is not build drift (seed 2711 false positive)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T22:40:00Z'
updated_date: '2026-12-07T22:40:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 1370100
card: "builddrift2"
no_milestone: "follow-up fix to the builddrift line (2375)"
branch: agent/builddrift2
lane: next
verified: U
owns:
  - "internal/leveler/drift.go"
  - "internal/leveler/builddrift_test.go"
  - "docs/probes/builddrift-clvl6-2026-12-07.md"
evidence: "go test -p 1 ./internal/leveler ./internal/bot on the worker host; log of seed 2711 (level.fresh-andariel-sorc-a_Sorceress_2711.bot.log line 28027)"
result: "Drift now accepts the spent points when they follow the table with any number of the held quest points counted (all down to none): a quest point claimed after the next row's level cannot be spent earlier. Seed 2711 fired once at clvl 6 (Fire Bolt 4 + Static Field 1, Den point held) and converged. Test on Sorceress, Paladin and Amazon tables. Offline only, not re-run live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: invariant build-drift fired once in the earned Sorceress run seed 2711 although the planner followed the table (docs/probes/builddrift-clvl6-2026-12-07.md). Done when: a late quest point is not drift and a real drift still is.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Drift accepts a quest point claimed after the next row's level, on Sorceress, Paladin and Amazon tables
- [x] #2 A point bought from a later row is still drift
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
