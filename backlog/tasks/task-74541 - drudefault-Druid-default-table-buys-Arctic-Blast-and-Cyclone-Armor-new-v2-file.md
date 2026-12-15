---
id: TASK-74541
title: >-
  drudefault: Druid default table buys Arctic Blast and Cyclone Armor (new -v2
  file)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T05:13:00Z'
updated_date: '2026-12-15T22:39:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 68816000
card: "drudefault"
branch: agent/tablesplan
lane: next
verified: U
evidence: "merged via queue #3328 (commit 7cbf5bf, 2026-12-15); not verified live"
result: "merged, not verified live: druid_fire_normal30-v2 (Arctic Blast clvl 17, Cyclone Armor clvl 18, Fissure 17 points) is the fresh Druid table via freshBuild (card tablewire); old table stays; data in internal/plandata; plandata tests and TestBuildTablesConsistent pass"
owns:
  - "internal/plandata/"
  - "internal/combat/classdata/profiles.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner popup 2026-12-14: buy Cyclone Armor (not delete the row) and use -v2 files. Cost about two Fissure points for about 40 absorbed damage. Research T2. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a druid_fire_normal30-v2 build file buys Arctic Blast and Cyclone Armor from rows 17 and 18 of druid_fire_guide (two Fissure points move), wired through freshBuild like the Sorceress and Paladin; the old table stays
- [x] #2 the tablecover test and internal/plandata skillpoints tests pass; TestBuildTablesConsistent passes
<!-- AC:END -->
