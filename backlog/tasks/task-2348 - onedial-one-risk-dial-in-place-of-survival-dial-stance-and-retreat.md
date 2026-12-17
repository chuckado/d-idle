---
id: TASK-2348
title: 'onedial: one risk dial in place of survival dial, stance and retreat'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-2347
priority: medium
ordinal: 744348
card: "onedial"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
lane: next
lane_note: "unblocked: the owner decided in ADR 0034 (2026-12-05), docs/decisions.md line 10"
verified: U
owns:
  - "internal/survival/params.json"
  - "internal/survival/params.go"
  - "internal/decide/policy_chores.json"
  - "internal/survival/onedial_test.go"
  - "docs/policy-sheet.md"
evidence: "docs/design/player-questions-review-2026-12-05.md (review, read-only; sections named in the description)"
result: "PROPOSAL from the player questions review of 2026-12-05, not started. Nothing is built or verified."
controls: "not a measurement yet: proposal card; the variable-control lines are filled when the card is pulled"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Three controls set the hero's boldness today: the survival dial, the sheet row stance and the sheet row retreat, 27 combinations (review section 4.1). Proposal pending the owner's decision. Done when: one dial with three positions drives all three, and a direction test on the held-out seeds passes per vetted plan.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 One dial (cautious, balanced, bold) sets the survival step-down, the stance knobs and the drink and retreat lines from one table; per-class values in data, an unknown class is an error
- [ ] #2 Direction test per plan on the same seeds: deaths do not rise toward cautious, progress does not rise toward cautious
- [ ] #3 Stored stance and retreat choices map to the nearest dial position with one log line
<!-- AC:END -->
