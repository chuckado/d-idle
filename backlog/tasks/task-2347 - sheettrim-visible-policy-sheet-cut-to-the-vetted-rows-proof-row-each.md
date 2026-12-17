---
id: TASK-2347
title: 'sheettrim: visible policy sheet cut to the vetted rows, proof row each'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - bot
  - chore
  - ladder
  - lane-bot
dependencies:
  - TASK-2343
priority: medium
ordinal: 744347
card: "sheettrim"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
lane: next
lane_note: "unblocked: the owner decided in ADR 0034 (2026-12-05), docs/decisions.md line 10"
verified: U
owns:
  - "internal/decide/policy_chores.json"
  - "internal/decide/policy_test.go"
  - "data/policyproof/README.md"
  - "docs/policy-sheet.md"
evidence: "docs/design/player-questions-review-2026-12-05.md (review, read-only; sections named in the description)"
result: "PROPOSAL from the player questions review of 2026-12-05, not started. Nothing is built or verified."
controls: "not a measurement yet: proposal card; the variable-control lines are filled when the card is pulled"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: A few dials is the owner's intent; 16 rows is not (review sections 3.1 and 4.2). The size limit and the list of rows are the owner's call (question 4). Proposal pending the owner's decision. Done when: the visible sheet holds the rows the owner kept, every visible non-default option has a proof row, and an option without one is hidden.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Rows the hero decides alone leave the visible sheet (kept as hidden data for Pacts and old logs); stored choices on removed rows fall back to default with one log line
- [ ] #2 Proof row per visible non-default option: scenario id plus a 2 h virtual soak on the economy gates, two builds; an option without a current row is hidden by a check
- [ ] #3 Budget check: visible rows and options per row against the numbers the owner set
<!-- AC:END -->
