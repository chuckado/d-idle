---
id: TASK-74569
title: 'closepass: honest evidence lines on the finished cards so auto-done can close them'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T19:35:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 68835000
card: "closepass"
no_milestone: "board drift root cause 2026-12-15 (lane-ops note)"
branch: agent/closepass
lane: now
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ~447 cards with all boxes ticked and their branch merged stay open because auto-done's follow-up commit is rejected by tools/precommit-cards.sh (check.py closing_findings): missing evidence: (and empty controls: on measuring kinds). One bad card blocks the whole follow-up commit. This card adds a TRUE evidence line (merge queue id, merge commit, date, 'not verified live' where so) to each eligible card; it does not change statuses (auto-done does that on its next cycle). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 each edited card gets evidence: with the real merge queue id, merge commit and date read from the queue store (~/.cache/d2-mergeq/queue.jsonl) and says not verified live unless the card's own result says verified; status, boxes, result and verified are not changed
- [ ] #2 skipped and listed in the result (not edited): cards with a non-live unticked box, cards of kind probe/drill/model-check/d2d-measure/gate (they need controls:), cards with verified outside live|offline|U, cards with no merged queue entry, cards whose evidence key already exists; python3 -I tools/backlog/check.py and tools/precommit-cards.sh --staged accept a closing edit of a sample of 10 edited cards (simulated by setting status Done in a scratch copy)
<!-- AC:END -->
