---
id: TASK-4410
title: 'repairauto: repair is automatic at every town visit (default mode always)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T20:00:00Z'
updated_date: '2026-12-07T02:14:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
dependencies: []
priority: high
ordinal: 744100
card: "repairauto"
no_milestone: "owner decision 2026-12-06 after the earned Paladin run defence collapse"
branch: agent/repairauto
lane: next
verified: U
allow-adr: true
owns:
  - "internal/repair/"
  - "internal/decide/policy_chores.json"
  - "internal/watch/repairapi_test.go"
  - "internal/town/repairgate_test.go"
  - "data/unlocks/ladder.json"
  - "docs/repair.md"
  - "docs/decisions.md"
evidence: "go test -p 1 internal/repair town watch decide unlock drill cmd/d2bot ok on the worker host; offline only"
result: "Default repair mode is always (any damaged worn piece, every town visit, skipped without blocking when gold is short); manual stays as a free stricter option; repair_always ladder row retired (old saves keep loading, unknown ids are ignored). Tests on Sorceress and Paladin. NOT verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner popup 2026-12-06 "Always automatic" supersedes the 2026-11-09 player-gated repair; the earned Paladin run never repaired (76 visits, defence 58 to 5). Done when: the default repair mode is always, manual stays a free option, repair_always is retired from the ladder, tests on two classes pass, decisions.md Current truth says so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 default mode always; manual does not repair on its own (Paladin and Sorceress tests)
- [x] #2 gold-short visit skips without blocking; old saves with repair_always still load
- [x] #3 docs/decisions.md Current truth and docs/repair.md updated
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
