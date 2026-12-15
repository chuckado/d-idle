---
id: TASK-74469
title: 'lanedec-04: check_active_branches stays off; lanes are read from main plus the lane-* label'
status: Done
assignee:
  - user
created_date: '2026-12-14T19:43:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68769000
card: "lanedec-04"
branch: agent/lanedec-04
verified: offline
result: "DECIDED. check_active_branches stays OFF; the coordinator reconciles the board after merges; lanes list their cards from main with the lane-* label. Reason: cost and stale cards. Owner answered 2026-12-14 (popup, relayed by the coordinator): accepted the recommendation. Owner reviewed 2026-12-14 (one by one, relayed by the coordinator): KEPT: check_active_branches stays OFF. The docs/decisions.md line is drafted in docs/research/lanes-decisions-lines-draft-2026-12-14.md for the owner to check; the coordinator files it (agents may not edit that file); box 2 stays open until it is filed. FILED 2026-12-14 by card lanesfile (TASK-74506): docs/decisions.md index line, approved by the owner as written."
evidence: "Throwaway clone, 2,744 cards, 133 branches: backlog board export 0.8 s off, 42.7 s on (30 days), 3.3 s on (2 days); on adds 42 branch-only cards; function lte of the 1.55.3 binary sorts the working copy first."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 04 of the lane split (answered by the owner on 2026-12-14, see result:). Question and recommendation: Turn the Backlog.md branch scan on? Recommendation: no. Keep it off (owner decision 2026-12-05, card backlogcfg) and read the official board from main; a lane lists its cards with the lane-* label. If a combined view is wanted later, try active_branch_days 2 on the read-only board mirror only. Evidence: Measured in a throwaway clone, 2,744 cards and 133 branches: board export 0.8 s off, 42.7 s on (30 day window), 3.3 s on with a 2 day window; task create 42.8 s on. On adds 42 cards that exist only on unmerged branches (35 Proposed, from branches up to 16 days old). Installed 1.55.3 sorts the working copy first (function lte in the binary), so a checkout's own copy hides a newer one elsewhere; upstream issues 1024, 1324, 1325. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section 14, item 4). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [x] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
