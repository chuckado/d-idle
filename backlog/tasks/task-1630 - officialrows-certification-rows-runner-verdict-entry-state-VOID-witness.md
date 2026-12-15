---
id: TASK-1630
title: 'officialrows: certification rows, runner verdict, entry state, VOID, witness'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T18:14:00Z'
updated_date: '2026-12-04T19:18:00Z'
labels:
  - d2d
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 736000
card: "officialrows"
no_milestone: "follow-up of the testreview card"
branch: agent/officialrows
lane: next
verified: offline
result: "Official rows enforced offline (guards, stop_on boss_killed, preflight, entry state, VOID, witness report); unit and fake-game tests pass for Paladin and Sorceress. NOT verified live: no real labelled dry run was possible without a game slot. The corpus sets official-paladin-andariel and official-sorceress-andariel must be built with the recipe fields, and the lab wrapper must export D2D_ENGINE_COMMIT and D2D_DATA_VERSION. Entry values in data/gearTiers are S/U."
evidence: docs/official-rows.md
owns:
  - "cmd/d2scenario/official.go"
  - "cmd/d2scenario/official_test.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/seed.go"
  - "cmd/d2scenario/stop.go"
  - "cmd/d2scenario/main.go"
  - "internal/scenario/official.go"
  - "internal/scenario/officialguard.go"
  - "internal/scenario/official_test.go"
  - "internal/scenario/bossquests.json"
  - "internal/scenario/result.go"
  - "internal/scenario/geartier.go"
  - "internal/scenario/herosave.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "data/gearTiers/paladin.json"
  - "data/gearTiers/sorceress.json"
  - "tools/provingground/scenarios/official.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "docs/official-rows.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: review 2026-12-04 findings 2, 3, 4, 6, 9: official verdicts were hand-judged from scratch rows on dirty trees, clones had the target done, heroes entered at the wrong level and purse, and runs without the measured event read as fails. Done when: the runner enforces certification rows (docs/official-rows.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 official.* rows refused outside the repo, from a dirty tree or off origin/main (override relabels EXPLORATORY)
- [x] #2 budget.stop_on boss_killed ends the run and the runner writes GREEN, RED or VOID
- [x] #3 target-reachable preflight and corpus recipe fields
- [x] #4 entry state per gear tier, purse written down, level and merc refused
- [x] #5 VOID against FAIL classification with tests
- [x] #6 witness field and report-only witness command
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
