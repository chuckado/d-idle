---
id: TASK-2125
title: 'kolbotbarbmarks: Howl, Battle Cry, War Cry, Taunt, Find Item, Double Throw, side loop decision'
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
ordinal: 749000
card: "kolbotbarbmarks"
branch: agent/kolbotbarbmarks
lane: next
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "internal/combat/mark.go"
  - "internal/combat/slot_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay BarbarianAttacks.js rules: Howl for a scareable pack (12-19, 189-191), Battle Cry on curseable monsters within 5 (20-26, 205-209), War Cry for non elite monsters outside a boss list (28-35), Taunt at ranged and dangerous class lists (38-91), Find Item after a clear (Attacks/Barbarian.js:185-269). TestProfileSideLoops keeps the Barbarian a slot list class, which blocks mark rows: decide first. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Decision recorded: Barbarian gets mark rows (side loop) or the loadout slot design takes them
- [ ] #2 Howl, Battle Cry, War Cry rows with a source tag; life at or below 85 percent condition for Howl as a row field
- [ ] #3 Capability drivers for Whirlwind, Battle Command, Battle Cry, Find Item flipped through skb-unsupported with proof rows
- [ ] #4 Double Throw weapon count read or left out with a reason
<!-- AC:END -->
