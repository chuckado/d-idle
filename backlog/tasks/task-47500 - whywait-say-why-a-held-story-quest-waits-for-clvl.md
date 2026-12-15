---
id: TASK-47500
title: "whywait: say why a held story quest waits (road guard clvl floor)"
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T20:00:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: high
card: "whywait"
branch: agent/w-whywait
ship: on
evidence: "GET /api/glance needs row id training:<quest>, kind info"
no_milestone: "0.1.8 follow-up of the Neo barb stall finding"
verified: U
result: "Needs-you info row 'Training: Sisters to the Slaughter opens at clvl 10 (you are clvl 4)' while the board holds a quest with no ready chunk and the road guard is closed on level grounds; numbers from task.RouteLevelClosed (route.monasteryMinLevel), no literals; clears with the hold. Park banner unchanged. Runtime red before (scratch worktree off origin/main, no-behaviour shims so it compiles): TestTrainingNeedWordsTheGuardNumbers 'traininghold_test.go:27: barbarian clvl 4 no merc: closed false'; TestTrainingRowThroughTheGlanceWire (Barbarian and Sorceress at clvl 4, real Exec+Desk, glanceExtra run) 'traininghold_test.go:104: Barbarian clvl 4: no training row in []'; TestNoReadyHold 'parkhint_test.go:56: \"\" \"\" false'. The wire test also fails when the init extension is removed. The needs-you training golden renders a row the dom.js builds itself: render check only, no red claim. Not verified live."
owns:
  - "cmd/d2bot/traininghold.go"
  - "cmd/d2bot/traininghold_test.go"
  - "cmd/d2bot/glancewire.go"
  - "internal/task/route.go"
  - "internal/bot/routeguard.go"
  - "internal/questboard/auto.go"
  - "internal/questboard/parkhint.go"
  - "internal/questboard/parkhint_test.go"
  - "internal/watch/testdata/glancepanels"
---

## Acceptance Criteria
- [x] #1 Info need shown while the guard holds a quest; cleared when it opens
- [x] #2 Tests with fakes; golden only gains the new file

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
