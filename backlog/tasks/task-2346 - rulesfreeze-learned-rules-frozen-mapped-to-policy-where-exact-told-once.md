---
id: TASK-2346
title: 'rulesfreeze: learned rules frozen, mapped to policy where exact, told once'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - bot
  - feature
  - ladder
dependencies:
  - TASK-2344
priority: low
ordinal: 744346
card: "rulesfreeze"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
lane: next
lane_note: "unblocked: the owner decided in ADR 0034 (2026-12-05), docs/decisions.md line 10"
verified: U
owns:
  - "internal/decide/store.go"
  - "internal/decide/persist.go"
  - "internal/decide/rulesfreeze.go"
  - "internal/decide/rulesfreeze_test.go"
  - "internal/watch/returnscreen.go"
evidence: "docs/design/player-questions-review-2026-12-05.md (review, read-only; sections named in the description)"
result: "PROPOSAL from the player questions review of 2026-12-05, not started. Nothing is built or verified."
controls: "not a measurement yet: proposal card; the variable-control lines are filled when the card is pulled"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Rules are a pure function of the log, so retiring answer-taught rules is a replay filter and loses nothing (review section 4.4). Players who taught rules must be told. Proposal pending the owner's decision. Done when: with cards off no answer-taught rule acts, an exact match becomes the sheet option, and one return-screen line says how many habits were retired.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Replay skips rules taught by answers when cards are off; the log is untouched and the filter is reversible by the knob
- [ ] #2 A learned rule that equals one policy option exactly sets that option (logged as a policy line); others are dropped from behaviour only
- [ ] #3 One return-screen line on the first start after the change; fixture test with a profile that holds rules, two classes
<!-- AC:END -->
