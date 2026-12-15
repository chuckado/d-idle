---
id: TASK-74541
title: 'drudefault: Druid default table buys Arctic Blast and Cyclone Armor (new -v2 file)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T05:13:00Z'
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
partial: true
partial_reason: "the files the work needs are outside owns (see result); the coordinator widens owns or splits a wiring card"
result: "partial, not merged, not verified live: plandata part done (druid_fire_normal30-v2 (rows 17, 18; Fissure 17 points) file, selector self-registration, catalog entry, plandata tests green); the freshBuild entry and the files other packages need for any new table (leveler/build.go, gear/gear.go buildNames, buildlint allowlist, combat tablerotations golden, buildfile share_test, reach known_flags) are outside owns and wait for a widened card"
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
- [ ] #1 a druid_fire_normal30-v2 build file buys Arctic Blast and Cyclone Armor from rows 17 and 18 of druid_fire_guide (two Fissure points move), wired through freshBuild like the Sorceress and Paladin; the old table stays
- [ ] #2 the tablecover test and internal/plandata skillpoints tests pass; TestBuildTablesConsistent passes
<!-- AC:END -->
