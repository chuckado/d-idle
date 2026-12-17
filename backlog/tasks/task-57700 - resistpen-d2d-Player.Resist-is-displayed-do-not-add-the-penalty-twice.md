---
id: TASK-57700
title: >-
  resistpen: d2d Player.Resist is the displayed value, do not add the difficulty
  penalty twice
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T06:00:00Z'
updated_date: '2026-12-15T21:23:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 36905100
card: "resistpen"
no_milestone: "bot-side basis bug, held for the owner decision"
branch: agent/land019-p6
lane: later
verified: U
evidence: "merged via queue #3160 (commit 2ca3afb, 2026-12-13); not verified live"
result: "Fixed: d2.Player.ResistShown (set by the d2d reader, V-d2d fixture) makes leveler.RawResists undo the penalty once and ReadinessHero use ResistWithPenalty; the memory backend is unchanged. Tests red at runtime on eb4734b5d, green after. effcfg bfaf8094fdc6 unchanged. B3 (geargate/actgate/power floors vs the shown value) not touched. Not verified live."
owns:
  - "internal/d2dsrc/resistbasis_test.go"
  - "internal/bot/resistbasis_test.go"
  - "internal/d2dsrc/player.go"
  - "internal/d2/player.go"
  - "internal/leveler/resistgate.go"
  - "internal/bot/readinessfacts.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
docs/research/player-resist-raw-vs-displayed-2026-12-11.md B1, B2: the d2d reader fills Player.Resist with the panel value (penalty and cap applied) but leveler.RawResists and ReadinessHero treat it as raw, so ResistGate, diffready and readiness subtract the Nightmare/Hell penalty a second time.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 runtime-red tests on main: d2dsrc fixture through leveler.RawResists/ResistGate, ReadinessHero for Sorceress and Paladin at Nightmare
- [x] #2 fix (small, local, hash-neutral) makes them green
<!-- AC:END -->
