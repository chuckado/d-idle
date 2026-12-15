---
id: TASK-74544
title: 'assfade: Assassin default table buys 1 Fade point at clvl 18 (new -v2 file)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T05:14:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 68819000
card: "assfade"
branch: agent/tablesplan
lane: next
verified: U
partial: true
partial_reason: "the files the work needs are outside owns (see result); the coordinator widens owns or splits a wiring card"
result: "partial, not merged, not verified live: plandata part done (assassin_fireblast_normal30-v2 (Fade at clvl 18) file, selector self-registration, catalog entry, plandata tests green); the freshBuild entry and the files other packages need for any new table (leveler/build.go, gear/gear.go buildNames, buildlint allowlist, combat tablerotations golden, buildfile share_test, reach known_flags) are outside owns and wait for a widened card"
owns:
  - "internal/plandata/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: research T5, one-row change with a clear legal check. Proposed to the owner in the research doc question 3 (owner 2026-12-15: no objection). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 an assassin_fireblast_normal30-v2 build file adds 1 Fade point at clvl 18 or later (Quickness is already bought), with its goal file and golden rows, wired through freshBuild
- [ ] #2 internal/plandata tests and TestBuildTablesConsistent pass
<!-- AC:END -->
