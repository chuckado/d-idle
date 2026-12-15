---
id: TASK-74539
title: 'necrodefault: pin the summoner Necromancer default and the opt-in caster table'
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
ordinal: 68814000
card: "necrodefault"
branch: agent/tablesplan
lane: next
verified: U
partial: true
partial_reason: "the files the work needs are outside owns (see result); the coordinator widens owns or splits a wiring card"
result: "partial, not merged, not verified live: TestDefaultTablesAndOptIns pins necromancer_summoner_normal30 as default and necromancer_leveling_normal30 as opt-in (plus the Sorceress pair), decision and V probes recorded in the test comment; the build tag text (box 2) needs the mirror docs/plan/data/build-necromancer_summoner_normal30.json too (TestPlanDataMirror), which is outside owns; no row change"
owns:
  - "internal/plandata/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner popup 2026-12-14: keep the summoner Necromancer table as default, the Maxroll caster table stays opt-in. Research: docs/research/default-tables-five-classes-2026-12.md section 8 (T1). No row change; new data goes in -v2 files (owner, same popup). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a test in internal/plandata pins necromancer_summoner_normal30 as the default and necromancer_leveling_normal30 as opt-in
- [ ] #2 the build tag text records the owner decision 2026-12-14 and the V probes (necromancer-compare-2026-12-05, necrosolid-2026-12-06; both CHEATED, direction only)
<!-- AC:END -->
