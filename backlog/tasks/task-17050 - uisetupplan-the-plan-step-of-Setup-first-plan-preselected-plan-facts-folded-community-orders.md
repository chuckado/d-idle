---
id: TASK-17050
title: 'uisetupplan: the plan step of Setup, first plan preselected, plan facts, folded community orders'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T06:00:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 15002000
card: "uisetupplan"
no_milestone: "build pages redesign line card 3 (docs/research/ui-build-pages-review-2026-12-07.md)"
branch: agent/uisetupplan
lane: next
wireframe: "https://claude.ai/artifact/YTw7VLiGTVbce3LFP1tSzw"
verified: U
owns:
  - "internal/watch/web/characters.js"
  - "internal/watch/web/characters.css"
  - "internal/watch/web/characters.json"
  - "internal/watch/charactersui_test.go"
  - "tools/uishots/setupcheck.py"
result: "Plan step of Setup on the planfacts /api/plans: the first vetted plan is preselected and marked Suggested, No plan is the last radio and never preselected; each card shows the short name, one sentence, how it plays, three You will see lines (levels 12, 18, 30), run length and planned re-spends, a proof only when measured (one shared footnote otherwise); community orders are one folded group, named and described, never preselected; a what-is-a-plan line; radio group with aria-labelledby/describedby. Tests: node stub-DOM test, Go words test, setupcheck.py at 390 and 1280 for Sorceress and Paladin (all pass on the fixture viewer). Not verified on a live bot. Gap: POST /api/characters takes a build id, so a community order is sent as its build (the build's default order), not the specific order picked; needs charsel/plan.go to accept an order id."
exclusive: []
contracts: []
evidence: "Verify batch 3 (api-verify-20261217c, 2026-12-16): offline-proven on main: charactersui_test.go TestCharactersPlanStepWords and TestCharactersUIJS (preselect first vetted plan, No plan last, folded community orders, proof only when measured); web/characters.js planSuggested chip; go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ok. Still needs: setupcheck.py at 390 and 1280 px for Sorceress and Paladin (44 px controls)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: build pages redesign card 3 (docs/research/ui-build-pages-review-2026-12-07.md, problems 2, 3 and 12): Setup preselected "My own points", the plan cards could not be told apart and the community orders were one opaque card. Done when: the plan step preselects the first vetted plan, shows plan facts in plain words and folds the community orders.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The first vetted plan is preselected and marked, No plan is last and never preselected
- [x] #2 Cards show a short name, a sentence, three You will see lines and plan facts, with a proof only when measured
- [ ] #3 Community orders are one folded group, each named and described, never preselected; controls are 44 px or more at 390 and 1280
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
