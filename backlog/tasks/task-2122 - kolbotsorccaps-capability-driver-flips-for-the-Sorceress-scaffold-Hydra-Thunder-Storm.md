---
id: TASK-2122
title: 'kolbotsorccaps: capability driver flips for the Sorceress scaffold (Hydra, Thunder Storm)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 746000
card: "kolbotsorccaps"
branch: agent/kolbotsorccaps
lane: next
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "data/capabilities/proven.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The scaffold builds sorceress/meteor and sorceress/nova name Thunder Storm and Energy Shield; Hydra has capability driver none and no band. Flip a driver only with a green live or Proving Ground row (docs/loadout.md, Blocked skills). capabilities.json itself is owned by skb-unsupported: ask that card for the row change, this card carries the proof rows. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Hydra head census read live (summon count in Kolbot SkillData is 10 heads, S)
- [ ] #2 Thunder Storm and Energy Shield mana cost measured on the arena for the meteor build
- [ ] #3 Proof rows added to data/capabilities/proven.json for what passed
<!-- AC:END -->
