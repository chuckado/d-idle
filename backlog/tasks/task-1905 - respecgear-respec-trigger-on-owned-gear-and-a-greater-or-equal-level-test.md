---
id: TASK-1905
title: 'respecgear: respec trigger on owned gear and a greater-or-equal level test (SoloLeveling idea)'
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
ordinal: 764000
card: "respecgear"
no_milestone: "follows sololeveling research"
branch: agent/respecmerc
lane: later
verified: offline
evidence: "merged via queue #2230 (commit 6fe75c7, 2026-12-05); not verified live"
result: "respec steps take when_owned (item, min) tested greater-or-equal with the level (RespecDue, NextRespec); parse errors name the entry; tests with Paladin and Sorceress; ships dark with the respec driver; offline only, not verified live; the driver must fill RespecState.Owned from inventory, stash and worn (wiring card 2201)"
owns:
  - "internal/leveler/build.go"
  - "internal/leveler/respec.go"
  - "internal/leveler/respecwhen.go"
  - "internal/leveler/respecwhen_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling fires its second respec the moment the final gear exists (Globals.js lines 58-101) and a forced town trip at the respec level (MiscOverrides.js line 309), but tests clvl equality (Quest.js line 384), which can miss. Our respec design is level only (docs/design/respec-2026-11-30.md). Done when: a pure `RespecDue` takes at_clvl, an optional required item, token state and town state, uses greater-or-equal, and ships dark behind the existing respec knob. Does not change the design doc (not owned).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 RespecDue is pure and table driven; no class literal
- [x] #2 hero past at_clvl still gets the respec; hero without the required item does not
- [x] #3 two builds in tests
<!-- AC:END -->
