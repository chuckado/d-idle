---
id: TASK-1908
title: 'potionact: buy potions in the newest unlocked act town (SoloLeveling idea)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 767000
card: "potionact"
no_milestone: "follows sololeveling research"
branch: agent/potionact
lane: later
verified: U
partial: true
partial_reason: "the walk to another act's town is not wired (later card); only the pure chooser is on main"
result: "merged, not verified live. Chooser only: internal/town/potionact.go PotionActFor picks the newest unlocked act whose shop is reachable and returns 0 (keep the current town) when none qualifies; today's behaviour (buy in the town the hero stands in) is written in its header comment. The walk to another act's town is a later card; Normal Act 1 before Andariel is unchanged."
evidence: "internal/town/potionact_test.go TestPotionActFor (act 4 unreachable falls back to 3, nothing reachable returns 0)"
owns:
  - "internal/town/potionact.go"
  - "internal/town/potionact_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: in Normal SoloLeveling goes to the Act 2, 3 or 4 town for potions as soon as that act is open and the next is not (TownOverrides.js lines 421-431), because vendor stock rises by act. First step: check whether our town visit already routes potion buying this way (U); close the card as already done if it does. Done when: a pure chooser picks the act from unlocked acts and vendor reach.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 first: read the town code and write what we do today in the result
- [x] #2 chooser picks act N, falls back when the NPC is unreachable (fake town)
<!-- AC:END -->
