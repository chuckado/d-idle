---
id: TASK-74821
title: 'brokehero2: a hero with no town portal and gold below the kit is not sent to a waypoint-only area; the failsafe pause ladder does not replay the same failing travel'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T10:02:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-74804
  - TASK-50100
priority: high
ordinal: 68952000
card: "brokehero2"
no_milestone: "bot fix from the 2026-12-17 drain, held with dlgradbot"
branch: agent/brokehero2
lane: next
verified: U
result: "card only: the fix is not written yet; held with dlgradbot until the next drain pin; not verified live"
partial: true
partial_reason: "card filed by lane-bot from TASK-74804; the boxes stay open until the fix and its tests merge"
owns:
  - "internal/bot/goal.go"
  - "internal/bot/loop.go"
  - "internal/bot/brokehero2_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cause found by TASK-74804 (failsafestall) on the 2026-12-17 drain, seeds 6116 and 6117: clvl 12 hero, gold 1 to 8, no town portal, stood in Tristram after the Cain rescue; goal.go travel (about line 1595, 'no walk to a waypoint-only area, leaving by town portal first') fails with 'town: no town portal available', the 72 s no-progress rung fires, the pause ladder replays the same travel 4 times in 50 s wall (virtual pause runs about 60x), later the 60 virtual min campaign stall exits the run VOID. Overlap checked: TASK-50100 brokehero is research only (Paladin broke at Andariel, kit restock and merc revive spend; no code), TASK-240 poverty is the gold budget; neither forbids travel without a portal. Play-changing: HELD with dlgradbot until the next drain pin (coordinator 2026-12-17). Goal.go is the hot file: lane-bot is the integrator.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Travel to a waypoint-only area from a place with no walk route (Tristram to Black Marsh or Cave Level 1) is not attempted when the hero has no town portal scroll or tome and gold below the kit price; the planner picks another target or goes to the recovery chore; test with two builds (default Sorceress and a Paladin), data in the plan or class tables, no class literal in Go
- [ ] #2 The failsafe pause ladder (loop.go escalate, pauseBackoff, autoResumeIn) does not run the same failing travel again after a self pause that ended in seconds of wall time: backoff counted so a repeat of the same failing step is skipped or the pause measured in wall terms; test shows the ladder repeated at most once per identical failure
- [ ] #3 Result states merged not verified live; an earned Sorceress level run (the 6116 and 6117 scenario) reaches Andariel or logs the new line instead of the 60 virtual min campaign stall
<!-- AC:END -->
