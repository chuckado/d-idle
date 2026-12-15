---
id: TASK-15000
title: 'setupwire: Setup page on the new endpoints, plan plays style on Policy and /api/plans'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T23:40:00Z'
updated_date: '2026-12-07T23:40:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 15000000
card: "setupwire"
no_milestone: "wires cards uisetup (TASK-14300), heroplan14001 and setupapi (TASK-14500); stacked on agent/setupapi"
branch: agent/setupwire
lane: next
verified: U
owns:
  - "internal/watch/policysheet.go"
  - "internal/watch/policyplan_test.go"
  - "internal/watch/testdata/policysheet/"
  - "internal/watch/funwire.go"
  - "internal/watch/setupapi.go"
  - "internal/watch/web/characters.js"
  - "internal/watch/web/characters.json"
  - "internal/watch/charactersui_test.go"
  - "tools/uishots/setupcheck.py"
  - "internal/gamecheck/"
  - "internal/charsel/"
  - "internal/watch/setupapi_test.go"
  - "internal/watch/charactersapi.go"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/charwire.go"
  - "docs/charselect.md"
  - "backlog/tasks/task-14500 - setupapi-Setup-page-backend-gamecheck-plan-on-create-plan-catalogue.md"
evidence: "go vet and go test -p 1 internal/watch and tools/uishots on the worker host at nice 19; setupcheck.py against uishots serve at 390 and 1280 px ok; node stub-DOM walk-through"
result: "Policy plan card names the build of the hero's plan table (PlanForTable) with PlayStyle; /api/plans fills playStyle; Setup step 1 reads /api/setup/gamecheck, step 4 reads /api/plans?class= for any class, POST /api/characters sends plan, hardcore stays off. Offline only, not verified live."
wireframe: "n/a"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Setup page and the Policy plan card were built before their endpoints and the PlayStyle line existed. Done when: they use them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Policy plan card uses PlanForTable and PlayStyle
- [x] #2 /api/plans playStyle filled
- [x] #3 Setup page JS uses gamecheck, /api/plans?class= and sends plan on create
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
