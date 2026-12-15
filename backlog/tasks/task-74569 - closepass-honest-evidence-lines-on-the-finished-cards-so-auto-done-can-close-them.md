---
id: TASK-74569
title: >-
  closepass: honest evidence lines on the finished cards so auto-done can close
  them
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T19:35:00Z'
updated_date: '2026-12-15T19:50:00Z'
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
verified: offline
evidence: "python3 -I tools/backlog/check.py 0 findings; closing_findings simulated on 10 scratch cards, all ok"
result: "381 cards edited (one evidence: line each, queue id/merge commit/date from queue.jsonl by branch; 17 say verified live because their own result does, the rest not verified live). Skipped: 76 already have evidence, 53 unticked box, 54 measuring kind (need controls:): TASK-27350 TASK-27530 TASK-27650 TASK-28170 TASK-28190 TASK-28277 TASK-29800 TASK-30900 TASK-31620 TASK-31650 TASK-31740 TASK-32630 TASK-33650 TASK-34066 TASK-36300 TASK-36700 TASK-36900 TASK-41300 TASK-42100 TASK-44902 TASK-45200 TASK-53103 TASK-58401 TASK-59907 TASK-61805 TASK-65205 TASK-65210 TASK-65221 TASK-69104 TASK-69121 TASK-69124 TASK-69125 TASK-69136 TASK-74332 TASK-74333 TASK-74337 TASK-74348 TASK-74362 TASK-74369 TASK-74371 and 14 more; 38 invalid verified: TASK-1492 TASK-1871 TASK-1872 TASK-1874 TASK-1876 TASK-1905 TASK-1906 TASK-2002 TASK-2003 TASK-2004 TASK-2005 TASK-2690 TASK-27311 TASK-27960 TASK-28117 TASK-28118 TASK-28412 TASK-29310 TASK-29320 TASK-30510 TASK-31500 TASK-33210 TASK-34010 TASK-34061 TASK-37400 TASK-42000 TASK-42900 TASK-44900 TASK-45800 TASK-46600 TASK-46800 TASK-47800 TASK-50100 TASK-54000 TASK-58260 TASK-74308 TASK-74340 TASK-74540; 9 no merged queue entry: TASK-67605 TASK-69107 TASK-69131 TASK-71901 TASK-71919 TASK-74302 TASK-74316 TASK-74365 TASK-74392. Verified offline: python3 -I tools/backlog/check.py 0 findings; closing_findings and controls_findings on a scratch copy of 10 random edited cards (status Done, dates 2026-12-15) all ok. Not verified on a real merge."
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
- [x] #1 each edited card gets evidence: with the real merge queue id, merge commit and date read from the queue store (~/.cache/d2-mergeq/queue.jsonl) and says not verified live unless the card's own result says verified; status, boxes, result and verified are not changed
- [x] #2 skipped and listed in the result (not edited): cards with a non-live unticked box, cards of kind probe/drill/model-check/d2d-measure/gate (they need controls:), cards with verified outside live|offline|U, cards with no merged queue entry, cards whose evidence key already exists; python3 -I tools/backlog/check.py and tools/precommit-cards.sh --staged accept a closing edit of a sample of 10 edited cards (simulated by setting status Done in a scratch copy)
<!-- AC:END -->
