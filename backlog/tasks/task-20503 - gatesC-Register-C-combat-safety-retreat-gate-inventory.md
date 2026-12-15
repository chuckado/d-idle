---
id: TASK-20503
title: 'gatesC: Register C combat, safety, retreat and death gate inventory'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T16:00:00Z'
updated_date: '2026-12-08T16:00:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 735000
card: "gatesC"
no_milestone: "user directive 2026-12-08: re-evaluate all progression gates against prior art"
branch: agent/gatesC
lane: next
verified: U
owns:
  - "docs/research/gates-C-combat-safety-2026-12-08.md"
evidence: "docs only; counts from the M4 copies of earned runs 2620-2627 and 2720-2722 (grep -c on bot.log)"
result: "Register C inventory: about 65 gate rows (survival ladder, crowd, rest and abort, danger and skip rules, hard-difficulty rules, kit and gear gates, death and ban and corpse rules, merc, hardcore overlay) with origin tags, per-run firing counts and a first verdict and test per row. Prior-art column left empty by design. Not run live; no code changed."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the user wants every combat, safety and retreat gate listed with its origin and evidence so prior art can be trusted until a measured failure. Done when: the register file exists with a row per gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/gates-C-combat-safety-2026-12-08.md lists every gate in scope with value, origin tag, evidence and a test
- [x] #2 earned-run firing counts for chicken, crowd, portal refusal, deaths and bans are in the file
<!-- AC:END -->
