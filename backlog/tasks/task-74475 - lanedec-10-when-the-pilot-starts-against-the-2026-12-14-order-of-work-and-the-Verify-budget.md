---
id: TASK-74475
title: 'lanedec-10: when the pilot starts, against the 2026-12-14 order of work and the Verify budget'
status: Done
assignee:
  - user
created_date: '2026-12-14T19:44:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68775000
card: "lanedec-10"
branch: agent/lanedec-10
verified: offline
result: "DECIDED. The pilot's tooling cards start now; the ui lane is the pilot; lanes 2 and 3 wait for the pilot's go and the order of work. Reason: the tooling cards are docs and tooling, and the pilot's ui cards are ui work that happens anyway. Owner answered 2026-12-14 (popup, relayed by the coordinator): accepted the recommendation. Owner reviewed 2026-12-14 (one by one, relayed by the coordinator): KEPT, in this ORDER, each merged before the next starts: main green first, then lanemanifest, lanelink, uici, wirepin (the cards' dependencies now form exactly that chain). Note: lanemanifest must leave room for the AREAS level another agent may add (branch agent/areas): its manifest accepts an optional area field per path and ignores it for lane checks (acceptance box 5 of TASK-74477). The docs/decisions.md line is drafted in docs/research/lanes-decisions-lines-draft-2026-12-14.md for the owner to check; the coordinator files it (agents may not edit that file); box 2 stays open until it is filed. FILED 2026-12-14 by card lanesfile (TASK-74506): docs/decisions.md index line, approved by the owner as written."
evidence: "docs/decisions.md Current truth, Order of work (2026-12-14) and review decision 11."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 10 of the lane split (answered by the owner on 2026-12-14, see result:). Question and recommendation: When does the lane pilot start? The 2026-12-14 order of work puts process changes last (after earned Act 1, the tester evening, earned Act 2, the away digest) and ties new code branches to the Verify column. Recommendation: the pilot's tooling cards are docs and tooling only and may start now; the pilot's ui cards are ordinary ui work already planned, so the pilot costs no extra code branch. Lanes 2 and 3 wait for the order of work. Evidence: docs/decisions.md Current truth: Order of work (owner popup 2026-12-14, review decision 1) and review decision 11 (daily merge budget tied to the Verify column). Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section 14, item 10). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [x] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
