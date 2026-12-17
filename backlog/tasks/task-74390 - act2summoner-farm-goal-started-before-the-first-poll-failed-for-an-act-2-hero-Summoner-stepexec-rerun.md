---
id: TASK-74390
title: >-
  act2summoner: farm goal started before the first poll failed for an act 2
  hero; Summoner stepexec rerun
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T19:43:00Z'
updated_date: '2026-12-15T21:26:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 68741000
card: "act2summoner"
no_milestone: "act 2 closing push"
branch: agent/act2-summoner
lane: next
verified: U
evidence: "merged via queue #3202 (commit 1ed84f5, 2026-12-13); not verified live"
owns:
  - "internal/bot/runner.go"
  - "internal/bot/actallowed_test.go"
  - "internal/bot/runner_test.go"
  - "internal/boss/run.go"
  - "internal/boss/anchorwalk_test.go"
  - "internal/nav/arcane74_test.go"
  - "internal/nav/testdata/arcane74.grid.gz"
  - "internal/d2dworld/gridcapture.go"
  - "data/stepgrounds/steps.json"
  - "tools/provingground/scenarios/stepexec-act2chunks.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/stepgrounds_gen.json"
  - "internal/nav/arcane74pads_test.go"
  - "internal/nav/nav.go"
  - "internal/nav/testdata/arcane74.presets.txt"
  - "internal/d2dworld/world.go"
  - "docs/probes/act2-summoner-2026-12-13.md"
exclusive: []
contracts: []
result: "Palace Cellar step ground GREEN 2/3 (run 20261213-144128) after Runner.actAllowed fix. drill.act2.summoner.stepexec GREEN 3/3 on Sorceress (run 20261213-154610) and Paladin (run 20261213-155524) after: kit mana (stats 9/8) for the Sorceress Teleport hops, boss.gotoAnchor re-issuing a capped walk that made progress, and a stuck seam walk trying a teleport pad (nav.GoTo). Level-74 grid and presets fixtures captured read-only. Lab engine, CHEATED setup, writes after start 0, not verified on the real game. docs/probes/act2-summoner-2026-12-13.md."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Palace Cellar step ground and the Summoner stepexec drill were RED. Done when: causes found, the first fixed, both judged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 travel_palace_cellar step ground GREEN 2/3 on Paladin seed 11
- [x] #2 drill.act2.summoner.stepexec rerun and judged
<!-- AC:END -->
