---
id: TASK-14001
title: 'heroplan: /api/hero carries plan {name, style, proof}'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T22:50:00Z'
updated_date: '2026-12-07T22:50:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 735000
card: "heroplan"
no_milestone: "follows uihdr and uipolicy2"
branch: agent/heroplan14001
lane: next
verified: U
owns:
  - "internal/watch/heroplan.go"
  - "internal/watch/heroplan_test.go"
  - "internal/watch/hero.go"
  - "internal/watch/hub.go"
  - "internal/plandata/catalog.go"
  - "internal/plandata/build-catalog.json"
  - "internal/points/deskstore.go"
  - "cmd/d2bot/ladder.go"
evidence: "go vet and go test -p 1 for plandata, points, watch on the worker host at nice 19; Paladin and Sorceress fixtures in heroplan_test.go"
result: "GET /api/hero gets the additive plan {name, style, proof}: name = the catalogue build that owns the plan table the hero follows (points.Desk.ActiveTable, wired in ladder.go), style = new catalogue field playStyle (written for all 22 builds), proof = Build.ProofLine, empty until a rating is measured (no label counts exist yet). Absent while no table is known. Class-agnostic. NOT verified live. The Policy plan card (uipolicy2, #2421) is not merged: after it merges its catalogPlan should call watch.PlanForTable(points ActiveTable, class) and use PlayStyle instead of Identity; not done here."
exclusive: []
contracts: []
wireframe: n/a
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the header chip (uihdr) and the Policy plan card need the active plan from the backend. Done when: /api/hero returns plan {name, style, proof} from the catalogue.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 /api/hero carries plan {name, style, proof}, absent without a known table
- [x] #2 Paladin and Sorceress tests; playStyle on every catalogue build
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
