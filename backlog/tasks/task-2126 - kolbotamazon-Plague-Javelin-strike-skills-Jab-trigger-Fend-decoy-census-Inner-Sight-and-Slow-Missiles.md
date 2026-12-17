---
id: TASK-2126
title: 'kolbotamazon: Plague Javelin, strike skills, Jab trigger, Fend, decoy census, Inner Sight and Slow Missiles'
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
ordinal: 750000
card: "kolbotamazon"
branch: agent/kolbotamazon
lane: next
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "internal/combat/classdata/profiles.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Amazon rows from Attacks/Amazon.js and SoloPlay AmazonAttacks.js: Plague Javelin and Lightning Fury for mana burned packs (56-62), Jab when the main skill is immune and physical is not (177-185), Inner Sight and Slow Missiles on bosses (94-118), Decoy from Nightmare on (87-120). amazon/lightningfury and the Strafe band already carry the first rows. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Mark driver confirmed for a target row (Inner Sight, Slow Missiles) by a unit test on two classes
- [ ] #2 Decoy census check: does the decoy count as a minion
- [ ] #3 Jab immune trigger as a row
- [ ] #4 Plague Javelin and strike skills as bands in a non default build
<!-- AC:END -->
