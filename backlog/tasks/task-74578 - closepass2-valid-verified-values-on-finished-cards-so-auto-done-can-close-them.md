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
evidence: "python3 -I tools/backlog/check.py 0 findings; closing_findings on a scratch copy of 13 edited cards"
result: "20 cards edited (card old->new, reason): 1621 S->live (clips recorded live, lab d2d); 1702 V->live (d2dwalk 23 seeds drill); 1800 V->live (34 Mac lab cells); 1815 V->live (Mac drill, notarization not); 2160 V->live (Mac GUI drill 0 fail); 2641 V->live (runner-judged arena cells); 2690 V->live (Mac lab rerun, writes 0); 74340 V->live (M4 lab engine check); 1905 S->offline (offline tests only); 1906 S->offline (offline tests only); 2460 V->offline (bash -n, script run); 26531 V->offline (offline manifest checks); 28412 V->offline (ctest, result says offline); 34061 V->offline (ctest pass); 58301 V->offline (buildlint, docs only); 74308 V->offline (worker host tests); 74524 V->offline (script test, merged); 74525 V->offline (script test, merged); 1731 S->U (static audit, nothing re-run); 74540 V->U (merged, not verified live). Counts: live 8, offline 10, U 2. Skipped: 7 Done and grandfathered (1603 1612 1613 1635 1639 1676 1703, created before 2026-12-05); 4 unfinished box open (1615 1661 1950 74395); 2 no box ticked (2201 2231); 1 no boxes (1817); the rest of the 38 were already valid or kinds out of scope. Extra scope: 7 cards merged since closepass got evidence: lines from queue.jsonl (1905 1906 2690 74308 74340 74540 74568; 2690 and 74340 say verified live, rest not verified live); 74562 74563 74564 74566 74573 and similar had no merged queue entry in the store yet. Verified offline: python3 -I tools/backlog/check.py 0 findings; closing_findings and controls_findings on a scratch copy of 13 edited cards set to Done: all ok except 28412 (no evidence: line, would need one). Not verified live."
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
- [x] #1 each of the cards in the closepass card result list with verified outside live|offline|U is edited to live, offline or U following the rule in the description, changing nothing else; the list of changes (card, old, new, reason in 6 words) is in this card's result
- [x] #2 python3 -I tools/backlog/check.py reports no new findings and closing_findings accepts a scratch copy of 10 edited cards set to Done
- [x] #3 evidence lines for cards merged since closepass (queue id, commit, date from queue.jsonl by branch; verified live wording only where the card result says so)
<!-- AC:END -->
