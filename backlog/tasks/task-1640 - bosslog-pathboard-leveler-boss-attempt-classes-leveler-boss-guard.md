---
id: TASK-1640
title: 'bosslog: path=board|leveler, boss attempt classes, leveler boss guard'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T18:43:00Z'
updated_date: '2026-12-04T23:27:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 737000
card: "bosslog"
no_milestone: "follows killbar (TASK-1636) owner decisions 2026-12-04"
branch: agent/bosslog
lane: next
verified: offline
ship: on
evidence: "go test ./internal/attempt ./internal/journal ./cmd/d2why ./internal/scenario (goldens attempts-paladin, attempts-sorceress; TestLevelerKillIsVoid) and go test -run BossGuard ./internal/bot (TestBossGuardTreatsBothPlansTheSame, TestBossGuardRunnerExcludesWhileGateUnmet)"
controls: "free: offline code and fixtures only, no measured run. Claim: the logs and results classify boss kills and attempts as the design doc says; nothing here measures a hero. Can fail: the two-build guard test asserts first that the Paladin v3 and Sorceress fallback plans differ on area 37 without the guard."
result: "Done offline, not verified live. path=board|leveler on boss kill lines and the boss run line (Fighter.SetBoard set by Runner.setBossRun); official rows void a GREEN whose boss kill was only path=leveler (scenario.BossKillPath); boss run gains class/cause/detail from internal/attempt, journal ev=attempt and ev=stall, d2why -attempts; leveler guard is data (boss_guard on the progression row, area from encounters.json stage.area, no knob, ships on); stale purpose text of area 37 corrected, numbers unchanged. Build-specific: none in Go; the guard row is in progression-normal.json (Sorceress fallback plan), the Paladin v3 plan has no area 37 slice."
owns:
  - "cmd/d2bot/adapters.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2why/main.go"
  - "cmd/d2why/main_test.go"
  - "docs/journal.md"
  - "docs/official-rows.md"
  - "internal/attempt/attempt.go"
  - "internal/attempt/attempt_test.go"
  - "internal/bot/bossguard.go"
  - "internal/bot/bossguard_test.go"
  - "internal/bot/farm.go"
  - "internal/bot/journal.go"
  - "internal/bot/journal_test.go"
  - "internal/bot/plan.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/task.go"
  - "internal/combat/fight.go"
  - "internal/combat/fighter.go"
  - "internal/combat/killpath_test.go"
  - "internal/journal/attempts.go"
  - "internal/journal/journal.go"
  - "internal/journal/journal_test.go"
  - "internal/journal/reduce.go"
  - "internal/journal/report.go"
  - "internal/plandata/progression-normal.json"
  - "internal/scenario/official.go"
  - "internal/scenario/official_test.go"
  - "internal/journal/testdata/attempts-paladin.jsonl"
  - "internal/journal/testdata/attempts-paladin.attempts.golden"
  - "internal/journal/testdata/attempts-sorceress.jsonl"
  - "internal/journal/testdata/attempts-sorceress.attempts.golden"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decisions 2026-12-04 from docs/research/boss-kill-quality-and-leveler-2026-12-04.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 boss kill and boss run lines carry path=board|leveler; d2why labels a leveler kill; official rows void a green from a leveler kill
- [x] #2 boss run carries class/cause/detail; journal ev=attempt and ev=stall; d2why -attempts
- [x] #3 leveler picker keeps out of an open boss dungeon while its act gate is unmet (data row boss_guard, area from encounters.json); stale purpose text fixed; two-build test
- [x] #4 tests, goldens, preflight pass
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
