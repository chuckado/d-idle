---
id: TASK-1875
title: 'act2targets: killFirstNames and buried maggots: Act 2 raisers and Sand Maggots are not modelled'
status: To Do
assignee:
  - pro-runner
created_date: '2026-12-05T13:00:00Z'
updated_date: '2026-12-05T13:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: low
ordinal: 739000
card: "act2targets"
no_milestone: "from the Act 2 fidelity bot findings"
lane: next
owns:
  - "internal/combat/target.go"
  - "internal/combat/act2targets_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
target.go:76 killFirstNames matches the Greater Mummy ids through unraveler (raise and heal) but not Radament (a raiser, class 229); Skeleton Mage is not a raiser (its SkeletonRaise slot is never cast). No code models a buried Sand Maggot (cannot be hit while buried, lays eggs every aip5 frames), so a hero that targets one wastes swings. Source: act2-monster-fidelity-b-dungeons B2 and B3, c-late B5. Build flexibility: the fix is data (a row or field in the monster table, plan data or combat profile), never a monster name or class check in Go; unknown rows return an error that names the row; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Kill-first status comes from a data field (raises or buffs others) filled from the skills table, not a name fragment list; Radament is covered, Skeleton Mage is not
- [ ] #2 A buried Sand Maggot is not chosen as a target until it surfaces; unit test with a synthetic snapshot
- [ ] #3 Tests run for the default Sorceress and one other build; the card result says what is verified live and what is not
<!-- AC:END -->
