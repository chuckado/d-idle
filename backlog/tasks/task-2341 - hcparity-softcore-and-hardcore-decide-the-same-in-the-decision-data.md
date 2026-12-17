---
id: TASK-2341
title: 'hcparity: softcore and hardcore decide the same in the decision data'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - bot
  - chore
  - ladder
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 744341
card: "hcparity"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
lane: next
verified: offline
owns:
  - "internal/decide/catalogue.json"
  - "internal/decide/context.go"
  - "internal/decide/rulefile.go"
  - "internal/decide/hcparity_test.go"
  - "internal/ladder/ladder.go"
  - "internal/bot/death.go"
  - "internal/bot/goldsweep.go"
evidence: "docs/design/player-questions-review-2026-12-05.md (review, read-only; sections named in the description)"
result: "Done on branch agent/questionswave1 (offline, tests): hc risk rows and the t2.failstreak hardcore default removed from the catalogue and rule file; Build keeps hc as a constant 'normal' in the key (key shape and stored keys unchanged, so no catalogue v5 migration was needed); TestHardcoreDecidesLikeSoftcore walks the whole rule-file universe (both flags, risk class and default equal), TestHardcoreFlagNeverReachesTheKey on two classes; corpse-run and gold-sweep branches kept with a comment. Removing the hc field itself is left to qretire (2350). Not verified live (no hardcore hero can exist)."
controls: "not a measurement yet: proposal card; the variable-control lines are filled when the card is pulled"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Owner rule 2026-12-05: softcore and hardcore are identical except for what follows a death. Today hc is part of every context key, four risk tables and one default branch on it (review section 4.5). No hardcore hero can exist yet, so the change is cheap now. Proposal pending the owner's decision. Done when: a test walks the rule-file universe and gets the same decision for both modes, and a catalogue migration drops hc from stored keys.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hc is a constant in the always-on context key and gone from the four risk tables; t2.failstreak loses its hardcore default (catalogue stays version 4: the key shape is unchanged, so no migration; dropping the field is qretire)
- [x] #2 Test: for every point and context of the rule-file universe the decision is equal with the hardcore flag on and off (two classes)
- [x] #3 The corpse-run and gold-sweep branches in internal/bot stay and carry a comment naming the rule (they are consequences of death)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
