---
id: TASK-16501
title: 'planfacts: plan facts in the catalogue, /api/plans and the Setup fixtures'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T05:07:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 15001000
card: "planfacts"
no_milestone: "build pages redesign line card 1 (docs/research/ui-build-pages-review-2026-12-07.md)"
branch: agent/planfacts
lane: next
verified: U
owns:
  - "internal/plandata/catalog.go"
  - "internal/plandata/catalog_test.go"
  - "internal/plandata/build-catalog.json"
  - "internal/plandata/planfacts.go"
  - "internal/plandata/planfacts_test.go"
  - "internal/watch/setupapi.go"
  - "internal/watch/setupapi_test.go"
  - "internal/watch/heroplan.go"
  - "internal/watch/testdata/policysheet/*"
  - "tools/uishots/fixtures_setup.go"
  - "tools/uishots/fixtures_setup_test.go"
  - "tools/uishots/serve.go"
result: "internal/plandata/planfacts.go: facts (shortName, sentence, playsLike, You will see lines at level 12/18/30 derived from the default plan table rows and the new catalogue skillWords, plan length, planned re-spends, proof state); GET /api/plans lists vetted plans first (default on the first) and community orders apart; /api/hero plan carries facts; distinct vetted styles; fixture viewer serves /api/plans and /api/setup/gamecheck. Build-specific data: skillWords and playStyle in build-catalog.json. Offline tests only, not verified live; page JS untouched (card uisetupplan)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: build pages redesign card 1 (docs/research/ui-build-pages-review-2026-12-07.md): the plan cards need facts, a default and a community group. Done when: /api/plans and /api/hero plan carry the facts and the fixture viewer serves them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every plan has a facts set with You will see lines at level 12, 18 and 30 derived from its plan table, no raw ids
- [x] #2 /api/plans lists vetted plans first with default on the first, community orders apart; /api/hero plan carries facts
- [x] #3 The fixture viewer serves /api/plans and the game check for Sorceress and Paladin
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
