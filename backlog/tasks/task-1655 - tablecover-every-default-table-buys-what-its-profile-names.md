---
id: TASK-1655
title: 'tablecover: every default table buys what its profile names'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-04T19:50:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 741000
card: "tablecover"
branch: agent/skillcards
lane: later
evidence: docs/research/skill-usage-review-2026-12-04.md
verified: U
owns:
  - "internal/combat/tablecover_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review gaps 1, 7, 9. Per gap decide: add the skill to the table or delete the dead profile row so the profile says what the hero does (Druid, Paladin Holy Shield, Amazon). Draft test is in the agent/barbshouts branch, file internal/combat/tablecover_test.go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Generic test over all seven classes: the fresh default table buys by clvl 30 every skill its combat profile's bands and buff groups name
- [ ] #2 Known gaps are an explicit per-class list that may only shrink, each gap owned by a card
- [ ] #3 Gaps found by the draft run (agent/barbshouts 1f37f3d3c, before the Barbarian fix): Amazon Jab and Valkyrie; Assassin Fade; Druid Cyclone Armor; Paladin Holy Shield; Sorceress Charged Bolt, Chilling Armor, Shiver Armor; Barbarian Battle Orders, Frenzy, Shout; Necromancer none
<!-- AC:END -->
