---
id: TASK-17500
title: 'ordercreate: a new hero picked with a community order starts on that order, not the build default'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T01:00:00Z'
updated_date: '2026-12-08T01:00:00Z'
labels:
  - watch
  - bug
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 735000
card: "ordercreate"
wireframe: "n/a"
no_milestone: "stacked on agent/uisetupplan (#2452)"
branch: agent/ordercreate17500
lane: next
verified: U
owns:
  - "internal/charsel/plan.go"
  - "internal/charsel/charsel_test.go"
  - "internal/watch/web/characters.js"
  - "internal/watch/charactersui_test.go"
  - "internal/watch/web/characters.css"
  - "internal/watch/web/characters.json"
  - "tools/uishots/setupcheck.py"
  - "backlog/tasks/task-17050 - uisetupplan-the-plan-step-of-Setup-first-plan-preselected-plan-facts-folded-community-orders.md"
  - "backlog/tasks/task-17500 - ordercreate-a-new-hero-picked-with-a-community-order-starts-on-that-order-not-the-build-default.md"
evidence: "go vet and go test -p 1 ./internal/charsel ./internal/watch at nice 19 on the worker"
result: "POST /api/characters plan accepts an order id (a plan table of the chosen class) next to a build id; RecordPlan locks that table. Wrong-class and unknown ids are a 400 naming the id and class. Setup JS posts o.id (one-line change in card uisetupplan's file). Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Setup plan step offered community orders but created the hero on the build's default order. Done when: the picked order's table is the one locked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 charsel accepts build ids and order ids, rejects wrong-class and unknown ids naming them (Paladin, Sorceress, Necromancer tested)
- [x] #2 the Setup JS posts the order id
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
