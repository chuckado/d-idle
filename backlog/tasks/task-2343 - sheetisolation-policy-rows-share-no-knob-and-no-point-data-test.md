---
id: TASK-2343
title: 'sheetisolation: policy rows share no knob and no point (data test)'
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
ordinal: 744343
card: "sheetisolation"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
lane: next
verified: offline
owns:
  - "internal/decide/policy_isolation_test.go"
evidence: "docs/design/player-questions-review-2026-12-05.md (review, read-only; sections named in the description)"
result: "internal/decide/policy_isolation_test.go: no knob and no decision point is set by two rows today (known-exception lists are empty); prints rows 16, visible options 53, product 99,202,320, 19,840,464 without unlock-gated options (matches the review). No behaviour or data change."
controls: "not a measurement yet: proposal card; the variable-control lines are filled when the card is pulled"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: The policy sheet has 16 rows and about 99 million visible combinations (review section 4.1). Options can be proven one at a time only if no two rows act on the same knob or decision point. Proposal pending the owner's decision. Done when: a test fails when two rows set the same knob or carry rules for the same point, lists today's overlaps as known, and prints the combination count.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Test over policy_chores.json: no knob and no decision point is set by two rows; today's overlaps listed by name as known exceptions, a new one fails
- [x] #2 The test prints rows, visible options and the product, so the number in the review can be recounted
- [x] #3 No behaviour and no data change
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
