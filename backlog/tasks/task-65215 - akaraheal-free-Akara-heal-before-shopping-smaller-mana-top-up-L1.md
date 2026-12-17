---
id: TASK-65215
title: 'akaraheal: free Akara heal before shopping, smaller mana top-up (L1)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T20:46:00Z'
updated_date: '2026-12-15T21:06:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 64604000
card: "akaraheal"
branch: agent/akaraheal
result: "OWNER-VISIBLE bot behaviour change (L1): fewer mana potions bought on a visit whose free Akara heal refilled the mana pool (top-up cut to MPFirst, the belt keeps its floor), heal order unchanged (no extra NPC open). Runtime-red on origin/main, green on tower (internal/town), effcfg hash bfaf8094fdc6 unchanged. Not verified live. Open question: the heal chore threshold (healBelowManaPct 30) is unchanged, a higher one needs a knob decision."
lane: next
verified: U
evidence: "merged via queue #2972 (commit 9ef2964, 2026-12-11); not verified live"
owns:
  - "internal/town"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 mana top-up shrinks to the field floor when the healer refilled mana
- [x] #2 unchanged when the heal does not refill mana
<!-- AC:END -->
