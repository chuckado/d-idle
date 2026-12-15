---
id: TASK-2344
title: 'cardsoff: one switch: no question card opens, policy then default'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - bot
  - feature
  - ladder
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 744344
card: "cardsoff"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
lane: next
lane_note: "proposal: waits for the owner decision on dropping the player questions (docs/design/player-questions-review-2026-12-05.md, section 8)"
verified: offline
owns:
  - "internal/decide/store.go"
  - "internal/decide/cardsoff_test.go"
  - "internal/env/tuning_ladder.go"
  - "cmd/d2bot/ladder.go"
  - "cmd/didlebundle/plan.go"
  - "deploy/d2d-container/entrypoint.sh"
  - "docs/t0-slice.md"
evidence: "docs/design/player-questions-review-2026-12-05.md (review, read-only; sections named in the description)"
result: "Knob ladder.cards (default 0, in internal/env/tuning_ladder.go, docs/knobs.md): Store.SetCards(false) makes Ask/AskWithDefault answer policy, else default or legacy, open no thought and read no learned rule; the observer still records every firing; 1 restores today's behaviour (TestCardsOffDecidesLikeTheDefaults on sorceress and paladin over all 26 points, TestCardsOffIgnoresLearnedRulesAndIsReversible). Bundle and container get it through the knob default (no env needed); a scripted --ladder-profile and the T0 drill set it to 1. docs/t0-slice.md has the banner. Arena proof: docs/probes/cardsoff-2026-12-05.md (see TASK-2370)."
controls: "not a measurement yet: proposal card; the variable-control lines are filled when the card is pulled"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: The owner proposes to drop the player-facing questions. The cheapest reversible step is a knob that stops thoughts from opening while policies and the legacy defaults keep answering (review section 4.7 step 4). Proposal pending the owner's decision. Done when: with the knob on no thought opens at any point, every decision equals policy or default, and the bundle and the container ship it on.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Knob (ships on; rollback is the knob): Ask never opens a thought; Decision.Source is policy or default; the Ask observer still records every firing
- [x] #2 Parity tests of internal/decide and internal/ladder stay green; a two-class test shows equal decisions with cards on and unanswered against cards off
- [x] #3 Bundle and container set it; docs/t0-slice.md gets a status banner
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
