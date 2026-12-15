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
branch: agent/assfade
lane: next
verified: U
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
