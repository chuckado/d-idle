---
id: TASK-74476
title: 'lanedec-11: a lane session leads workers; it is not the only hand in its lane'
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
ordinal: 68776000
card: "lanedec-11"
branch: agent/lanedec-11
verified: offline
result: "DECIDED. A lane session is the lane's lead: it pulls its ready cards, briefs one worker per card on its own agent/<card> branch and worktree, and tells the coordinator what to queue. Reason: one serial session per lane cannot carry the merge rate. Owner answered 2026-12-14 (popup, relayed by the coordinator): accepted the recommendation. Owner reviewed 2026-12-14 (one by one, relayed by the coordinator): KEPT: a lane lead plus workers (the lab lane of decision 12 is the exception: a lead and no workers). The docs/decisions.md line is drafted in docs/research/lanes-decisions-lines-draft-2026-12-14.md for the owner to check; the coordinator files it (agents may not edit that file); box 2 stays open until it is filed. FILED 2026-12-14 by card lanesfile (TASK-74506): docs/decisions.md index line, approved by the owner as written."
evidence: "git log --merges --first-parent since 2026-11-14: 2,329 merged branches in 30 days, 1,499 of them code; 52 ui branches merged on 2026-12-11 to 13."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 11 of the lane split (answered by the owner on 2026-12-14, see result:). Question and recommendation: Is a lane one session that does every card itself? Recommendation: no. A lane session is the lane's lead: it pulls its ready cards, briefs worker agents (one card, one agent/<card> branch, one worktree, as today), reviews their reports and tells the coordinator what to queue. One serial session per lane cannot carry the load. Evidence: git log --merges --first-parent since 2026-11-14: 2,329 merged branches in 30 days (78 a day), 1,499 of them code. Trunk practice wants branches that live days at most; a long-lived branch per lane would be the opposite. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section 14, item 11). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [x] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
