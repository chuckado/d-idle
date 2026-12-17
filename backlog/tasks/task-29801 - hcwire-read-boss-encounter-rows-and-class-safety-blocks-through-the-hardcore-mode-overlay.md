---
id: TASK-29801
title: >-
  hcwire: read boss encounter rows and class safety blocks through the hardcore
  mode overlay
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T16:10:00Z'
updated_date: '2026-12-15T20:43:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 28278000
card: "hcwire"
no_milestone: "owner scope 2026-12-10 hardcore chain"
branch: agent/hcwire
lane: next
verified: U
evidence: "merged via queue #2689 (commit aa0b5e4, 2026-12-10); not verified live"
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/types.go"
  - "internal/boss/hcwire_test.go"
  - "internal/combat/fighter.go"
  - "internal/combat/hcwire_test.go"
  - "internal/bot/mode.go"
  - "internal/bot/death.go"
  - "internal/bot/loop.go"
  - "internal/bot/actgate.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/bossstage.go"
  - "cmd/d2bot/adapters.go"
  - "cmd/d2bot/hcadapter_test.go"
  - "docs/modevars.md"
exclusive: []
contracts: []
result: "Hero.Hardcore (boss) and Fighter.SetHardcore (combat) read encounter rows and safety blocks through ForMode; zero diff without hardcore rows, effcfg config bfaf8094fdc6 unchanged; Paladin and Sorceress tested in both modes; no values added; not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Encounter rows are picked through ForMode for a hardcore hero; the fighter reads the safety rule through ForMode
- [x] #2 Zero diff without hardcore rows: effcfg hash unchanged, tests for Paladin and Sorceress in both modes
<!-- AC:END -->
