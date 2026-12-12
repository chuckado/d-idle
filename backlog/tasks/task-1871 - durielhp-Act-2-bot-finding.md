---
id: TASK-1871
title: 'durielhp: Duriel life is 3,995 in the unit, the Normal script says 4,757 (HP percent column)'
status: In Progress
assignee:
  - pro-runner
created_date: '2026-12-05T13:00:00Z'
updated_date: '2026-12-05T13:00:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: high
ordinal: 739000
card: "durielhp"
no_milestone: "from the Act 2 fidelity bot findings"
lane: next
owns:
  - "internal/boss/act2.go"
  - "internal/boss/act2_test.go"
  - "docs/act2.md"
  - "docs/liveruns-checks.md"
exclusive: []
contracts: []
branch: agent/durielhp
result: "Offline: docs fixed (act2.go comment already said 3,995); TestDurielNormalLifeIsNotTheTablePercent (internal/boss/act2_test.go) asserts ScaledHP(Duriel, Normal, level 22) = 3,995 via internal/data, passed on the worker host; skips without install. Timeout 15 min kept. Not verified live (no game). Data-driven, no class literal beyond the existing ClassDuriel constant."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/boss/act2.go:101 states Normal stats V: 4757 life for Duriel. 4,757 is the MonStats HP percent column; the unit's life is 3,995 (V run base row in monster-stats-trace, derivation in the Part D doc). Anything that reads 4,757 as hit points (timeouts, kill time model, the drill expectations in docs/act2.md D1 and docs/liveruns-checks.md) is 19 percent high. One-line data fix: correct the comment and every number derived from it, then pin it with a test that reads the Duriel row through internal/data and asserts the life formula gives 3,995. Source: docs/research/act2-monster-fidelity-d-bosses-2026-12-05.md section 10 B1. Order: this card first, then durielaura (same file). Build flexibility: the fix is data (a row or field in the monster table, plan data or combat profile), never a monster name or class check in Go; unknown rows return an error that names the row; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The 4,757 life figure is gone from internal/boss/act2.go, docs/act2.md and docs/liveruns-checks.md, replaced by 3,995 with the derivation
- [x] #2 A unit test reads the Duriel MonStats row through internal/data (skipped when the install is absent) and asserts Normal life 3,995; the script timeout and EscapePct are re-checked against it
- [x] #3 The card result says what is verified live and what is not
<!-- AC:END -->
