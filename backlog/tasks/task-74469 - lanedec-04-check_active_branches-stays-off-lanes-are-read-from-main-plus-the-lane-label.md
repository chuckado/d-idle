---
id: TASK-74469
title: 'lanedec-04: check_active_branches stays off; lanes are read from main plus the lane-* label'
status: Proposed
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
lane: waiting-owner
lane_note: "owner decision 04: check_active_branches stays off; lanes are read from main plus the lane-* label"
verified: U
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 04 of the lane split, waiting for the owner. Question and recommendation: Turn the Backlog.md branch scan on? Recommendation: no. Keep it off (owner decision 2026-12-05, card backlogcfg) and read the official board from main; a lane lists its cards with the lane-* label. If a combined view is wanted later, try active_branch_days 2 on the read-only board mirror only. Evidence: Measured in a throwaway clone, 2,744 cards and 133 branches: board export 0.8 s off, 42.7 s on (30 day window), 3.3 s on with a 2 day window; task create 42.8 s on. On adds 42 cards that exist only on unmerged branches (35 Proposed, from branches up to 16 days old). Installed 1.55.3 sorts the working copy first (function lte in the binary), so a checkout's own copy hides a newer one elsewhere; upstream issues 1024, 1324, 1325. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section OPEN QUESTIONS FOR THE OWNER, item 4). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [ ] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
