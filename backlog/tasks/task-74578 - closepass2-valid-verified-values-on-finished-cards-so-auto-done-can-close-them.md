---
id: TASK-74578
title: 'closepass2: valid verified values on finished cards so auto-done can close them'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T22:14:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68839000
card: "closepass2"
no_milestone: "close pass follow-up (closepass skipped 38 cards with verified outside live|offline|U)"
branch: agent/closepass2
lane: now
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: closepass (TASK-74569) listed 38 cards whose verified: is outside live|offline|U (values V, S or empty); the closing rule rejects them, so auto-done leaves them open and they can block siblings. This card sets each to the TRUE value from the card's own result: and evidence: text (live only if the result says it was verified live with a run or drill; offline if tests or offline proofs only; otherwise U). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 each of the cards in the closepass card result list with verified outside live|offline|U is edited to live, offline or U following the rule in the description, changing nothing else; the list of changes (card, old, new, reason in 6 words) is in this card's result
- [ ] #2 python3 -I tools/backlog/check.py reports no new findings and closing_findings accepts a scratch copy of 10 edited cards set to Done
<!-- AC:END -->
