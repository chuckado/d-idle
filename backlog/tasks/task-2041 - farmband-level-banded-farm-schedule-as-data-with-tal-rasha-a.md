---
id: TASK-2041
title: 'farmband: level banded farm schedule as data with Tal Rasha and Act 2 bridge'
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
ordinal: 802041
card: "farmband"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/farmband
lane: next
owns:
  - "internal/plandata/farmband.go"
  - "internal/plandata/farmband.json"
  - "internal/plandata/farmband_test.go"
exclusive: []
contracts: []
result: "Closed by owner popup 2026-12-12: the farm band table is already on main; the held bandfix card refines it; not verified live."
evidence: "internal/plandata/farmband.go, farmband.json, farmband_test.go; internal/bot/plan_farmband.go; tuning_leveler.go"
verified: offline
closed_by: owner popup 2026-12-12
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the default Sorceress needs 2,459 game minutes from clvl 14 to 21 mostly in Act 1 fields that pay little after clvl 18 (docs/research/act1-leveling-curve-2026-12-04.md). The Koolo fork keeps an ordered run list per difficulty with minLevel, maxLevel and lowGold per entry (docs/research/priorart/other-bots-and-tools-2026-12-05.md 3.2). Done when: a data table, per difficulty and class family, picks the farm run for each clvl (Act 1 fields, Tal Rasha's tombs and the Act 2 fields as the bridge, a gold run only while gold is short), read by the leveler through one function, with an error naming an unknown class or difficulty.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 farmband.json and a typed loader, tags V/S/U per row
- [ ] #2 Table test over clvl 12 to 30 for Sorceress and Paladin
- [ ] #3 Leveler reads the table behind a knob; default unchanged until the owner opens it
<!-- AC:END -->
