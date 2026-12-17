---
id: TASK-2345
title: 'returndecisions: return screen: what I decided, in place of missed questions'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - watch
  - feature
  - ladder
  - lane-api
dependencies:
  - TASK-2344
priority: medium
ordinal: 744345
card: "returndecisions"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
lane: next
lane_note: "unblocked: the owner decided in ADR 0034 (2026-12-05), docs/decisions.md line 10"
verified: U
owns:
  - "internal/watch/returnscreen.go"
  - "internal/watch/returnscreen_test.go"
  - "internal/watch/returndecisions.go"
  - "internal/watch/returndecisions_test.go"
  - "internal/watch/glance_questions.go"
  - "docs/return-screen.md"
evidence: "docs/design/player-questions-review-2026-12-05.md (review, read-only; sections named in the description)"
result: "PROPOSAL from the player questions review of 2026-12-05, not started. Nothing is built or verified."
controls: "not a measurement yet: proposal card; the variable-control lines are filled when the card is pulled"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: With no cards the missed-questions list and its two buttons have nothing to act on, and the decision log has to carry the trust that being asked carried (review sections 3.3 and 4.4). Proposal pending the owner's decision. Done when: the return screen lists the few notable calls with their reason, each with an 'I would have done otherwise' tap that only counts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Section 'What I decided while you were away': at most five notable decisions with the reason line; the missed-questions section and both buttons are gone when cards are off
- [ ] #2 The tap is stored per decision point as a count; it changes no behaviour; the count is in the session summary
- [ ] #3 Headless screenshot and fixture test; docs/return-screen.md updated
<!-- AC:END -->
