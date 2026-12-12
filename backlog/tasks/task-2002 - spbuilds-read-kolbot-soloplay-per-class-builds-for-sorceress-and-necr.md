---
id: TASK-2002
title: 'spbuilds: read Kolbot-SoloPlay per-class builds for Sorceress and Necromancer'
status: To Do
assignee:
  - pro-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T12:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: high
ordinal: 1808000
card: "spbuilds"
no_milestone: "from the prior art audit (priorartaudit)"
lane: next
branch: agent/spbuilds
result: "Note docs/research/priorart/spbuilds.md: Sorceress and Necromancer Start/Stepping/Leveling builds, respec flow, attack templates, Andariel gate (clvl 12) read at SoloPlay cf741fd; final-build tables and AutoBuild engine not read; not verified live (docs only)."
owns:
  - "docs/research/priorart/spbuilds.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: register row P005 is a High relevance source we only skimmed or never opened (docs/research/priorart/REGISTER.md). Done when: a note answers the questions below. Read: blizzhackers/kolbot-SoloPlay libs/SoloPlay/BuildFiles/sorceress/*, necromancer/*, Config/Sorceress.js, Config/Necromancer.js, Functions/ClassAttackOverrides/NecromancerAttacks.js, Functions/AutoBuildOverrides.js. Questions: point order, stat targets, attack slot per level band and the first Andariel fight clvl and kit, merc, potions carried, respec level and what it respecs into. Rules: docs/process/prior-art-sweep.md. Paraphrase only, no code copied, D2R facts marked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The real files named in the card were read and the note answers each question with V, S or U tags (file and line or URL)
- [x] #2 The note ends with the proposed register row changes (read status, owner, new rows found) and says what was not read
<!-- AC:END -->
