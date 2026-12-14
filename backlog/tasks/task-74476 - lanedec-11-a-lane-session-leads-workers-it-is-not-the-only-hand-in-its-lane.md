---
id: TASK-74476
title: 'lanedec-11: a lane session leads workers; it is not the only hand in its lane'
status: Proposed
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
ordinal: 68776000
card: "lanedec-11"
branch: agent/lanedec-11
lane: waiting-owner
lane_note: "owner decision 11: a lane session leads workers; it is not the only hand in its lane"
verified: U
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 11 of the lane split, waiting for the owner. Question and recommendation: Is a lane one session that does every card itself? Recommendation: no. A lane session is the lane's lead: it pulls its ready cards, briefs worker agents (one card, one agent/<card> branch, one worktree, as today), reviews their reports and tells the coordinator what to queue. One serial session per lane cannot carry the load. Evidence: git log --merges --first-parent since 2026-11-14: 2,329 merged branches in 30 days (78 a day), 1,499 of them code. Trunk practice wants branches that live days at most; a long-lived branch per lane would be the opposite. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section OPEN QUESTIONS FOR THE OWNER, item 11). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [ ] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
