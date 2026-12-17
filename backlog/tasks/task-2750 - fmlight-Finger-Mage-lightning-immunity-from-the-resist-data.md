---
id: TASK-2750
title: 'fmlight: Finger Mage lightning immunity from the resist data, not the name'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-06T16:20:00Z'
updated_date: '2026-12-06T16:20:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 2750000
card: "fmlight"
branch: agent/fmlight
lane: next
no_milestone: "follows the Act 4 fidelity audit"
verified: offline
owns:
  - "internal/combat/rules.go"
  - "internal/combat/rules_test.go"
  - "docs/difficulty.md"
evidence: "monstats ResLi fingermage1-5: Normal 40/50/60/60/60, Nightmare 50/60/75/75/75, Hell 100 (V read of the table cache); go test ./internal/combat with Paladin and Sorceress, Normal/Nightmare/Hell"
result: "The Finger Mage NoMelee/KeepRange rule now needs the target to be lightning immune (live stat-list resist, else the monstats row of the difficulty), so it applies in Hell only; melee builds no longer avoid Normal/Nightmare units. Build-specific: none, the data is the monstats table. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: rules.go treated every Finger Mage as lightning immune (act4fid finding). Done when: the rule follows the resist of the difficulty.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Resists verified against the monstats table (V read)
- [x] #2 Rule gated on the target's resist with the difficulty as input
- [x] #3 Tests with a melee and a caster class, Normal and Hell
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
