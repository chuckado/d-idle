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
verified: "offline"
owns:
  - "internal/watch/glance_questions.go"
  - "internal/watch/glance_questions_test.go"
  - "internal/watch/unlockalerts.go"
  - "internal/watch/unlockalerts_test.go"
  - "internal/watch/repairapi_test.go"
  - "data/alerts/rules.json"
evidence: "go vet ./internal/watch; go test -p 1 -count=1 -run 'TestOpenQuestion|TestQuestionKeeps|TestConfirmNeed|TestChoreAndRepair|TestAlert|Repair' ./internal/watch: ok"
result: "2026-12-17 offline check from main (worktree api-verify-b2): data/alerts/rules.json has gear_repaired and no proposal_waiting rule and no 'Repair now' text; tests pass for sorceress and paladin: TestOpenQuestionIsANeedsRow (quest.imbue still a need), TestChoreAndRepairThoughtsAreNotNeeds, repairapi tests (gear_broken then gear_repaired feed statements), TestAlertRulesShippedAndErrors, TestAlertsTickPactPauseNotProposal. Not verified live."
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
