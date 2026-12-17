---
id: TASK-58700
title: 'w-brcount: Blood Raven attempts ended by the hero''s own safety exit count'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-11T15:00:00Z'
updated_date: '2026-12-15T20:58:00Z'
labels:
  - bot-fix
  - bot
  - lane-bot
dependencies: []
priority: high
ordinal: 58700000
card: "w-brcount"
no_milestone: "h6 stall fix"
branch: agent/w-brcount
lane: next
verified: U
evidence: "merged via queue #2914 (commit cd64bd6, 2026-12-11); not verified live"
owns:
  - "internal/bot/broke.go"
  - "internal/bot/broke_test.go"
  - "internal/bot/task.go"
  - "internal/attempt/attempt.go"
  - "internal/attempt/attempt_test.go"
  - "cmd/d2bot/boss.go"
exclusive: []
contracts: []
result: "Blood Raven runs cut by the hero's own safety exit (safety town portal, chicken, crowd retreat/abandon, town trip due, death, left game) are counted attempts and raise the wait level; attempt.Classify gives them Behaviour/Misfire/retreat instead of Void/Harness. Stop, pause, new goal, re-plan, drinks, shutdown stay refunded. No knob, class-independent, data-free. Red on the base at runtime: TestKillBossBRCancelCauseThroughKillBoss 'safety town portal caster=true: attempts 0, want 1' (and wait level 0; Sorceress and Paladin). Play-cap park never cancels an action itself (playCapStep runs between steps; an in-flight run is cut by errPause), so it stays refunded; test asserts it, and the existing park tests (Parked: waiting for you) pass. A hero looping on town-portal exits now spends the 3-attempt budget and the wait level, so the board parks the quest by the existing rules (run E pattern; TestBloodRavenOwnExitLoopParks). effcfg hash base bfaf8094fdc6, tip bfaf8094fdc6 (unchanged, no knob). Unit tests only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fix the h6 stall defect from docs/probes/standin-soaks-h6-stall-2026-12-11.md: own safety exits were refunded as cancelled from outside.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 own safety exits count as attempts (Sorceress and Paladin tests)
- [x] #2 outside cancels stay refunded
- [x] #3 the run-G loop parks after 3 counted attempts
<!-- AC:END -->
