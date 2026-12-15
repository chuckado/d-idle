---
id: TASK-74556
title: >-
  necrotag: the summoner Necromancer table tag text records the 2026-12-14 owner
  decision and the V probes
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T14:49:00Z'
updated_date: '2026-12-15T22:40:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-74539
priority: low
ordinal: 68827000
card: "necrotag"
no_milestone: "completes box 2 of necrodefault"
branch: agent/necrotag
lane: next
verified: U
evidence: "merged via queue #3334 (commit 81fbeaa, 2026-12-15); not verified live"
owns:
  - "internal/plandata/build-necromancer_summoner_normal30.json"
  - "docs/plan/data/build-necromancer_summoner_normal30.json"
exclusive: []
contracts: []
result: "merged, not verified live; text only: tags of the summoner table record the 2026-12-14 owner decision and the two CHEATED V probes (direction only), no row changed"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: necrodefault (TASK-74539) pinned the default by test but its box 2 (tag text) needed the docs/plan/data mirror, outside its owns. Owner 2026-12-15 chose a separate card. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the tags text of necromancer_summoner_normal30 (plandata file and its docs/plan/data mirror, identical) records the owner decision 2026-12-14 (summoner stays default, Maxroll caster table opt-in) and the V probes necromancer-compare-2026-12-05 and necrosolid-2026-12-06 (both CHEATED, direction only)
- [x] #2 go test -count=1 -short -p 1 ./internal/plandata passes (TestPlanDataMirror, TestBuildTablesConsistent); no row changed
<!-- AC:END -->
