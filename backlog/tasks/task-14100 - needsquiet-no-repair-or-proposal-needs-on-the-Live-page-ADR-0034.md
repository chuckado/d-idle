---
id: TASK-14100
title: 'needsquiet: no repair, chore or proposal needs on the Live page (ADR 0034)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T22:55:00Z'
updated_date: '2026-12-07T22:55:00Z'
component: watch
labels:
  - watch
  - bug
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 14100000
card: "needsquiet"
wireframe: n/a
no_milestone: "follows uilive2 (TASK-13800)"
branch: agent/needsquiet
lane: next
verified: U
owns:
  - "internal/watch/glance_questions.go"
  - "internal/watch/glance_questions_test.go"
  - "internal/watch/unlockalerts.go"
  - "internal/watch/unlockalerts_test.go"
  - "internal/watch/repairapi_test.go"
  - "data/alerts/rules.json"
evidence: "go vet ./internal/watch ./cmd/d2bot and go test -p 1 ./internal/watch pass (on the worker host, nice 19); tests on sorceress and paladin"
result: "Removed need kinds: question for every decision point except t1.quest.imbue and t1.quest.cain (repair t1.repair, restock, retreat, identify, potions, town trips, gamble, mercenary, repeat/failstreak and the rest), confirm (learn-a-rule), and the proposal alert (rule proposal_waiting, 'awaits your word'; the return-screen section stays, ADR 0034 item 2). Alert texts gear_low and gear_broken no longer say 'Press Repair now' (the hero repairs on its own); new free feed statement gear_repaired 'Repaired your X'. Kept: quest choices, hand-in and awaiting_choice rows (questwire), stuck, blocked, respec, points, vault keep, pause. Verified by unit tests only, not live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ADR 0034, fights and chores never wait. Done when: the Needs you feed carries no repair, chore or proposal question.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A broken weapon gives a feed statement and no need (Paladin and Sorceress)
- [x] #2 A proposal gives no alert or need; the quest choice still gives its need
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
