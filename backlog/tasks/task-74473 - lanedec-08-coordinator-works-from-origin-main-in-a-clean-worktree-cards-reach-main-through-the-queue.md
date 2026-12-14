---
id: TASK-74473
title: 'lanedec-08: coordinator: works from origin/main in a clean worktree; cards reach main through the queue'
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
ordinal: 68773000
card: "lanedec-08"
branch: agent/lanedec-08
lane: waiting-owner
lane_note: "owner decision 08: coordinator: works from origin/main in a clean worktree; cards reach main through the queue"
verified: U
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 08 of the lane split, waiting for the owner. Question and recommendation: What may the coordinator touch, and where does it run? Recommendation: it runs in its own clean worktree at origin/main (the shared checkout is a detached HEAD and its local main is stale). It writes only backlog/ (cards, milestones), the generated shared files through the merge step, and decision records when the owner decided. Card batches go to main as a card-only branch through the queue's docs-only fast path, because nothing commits on main directly. Its handoff file moves from the home cache into the private ops repo. Evidence: git -C <shared checkout> rev-parse --abbrev-ref HEAD prints HEAD; local main is a70085e18, origin/main 609a844c8. AGENTS.md: agents never push; the merge queue worker pushes main. The session cap hook reads the handoff from the home cache, outside every repo. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section OPEN QUESTIONS FOR THE OWNER, item 8). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [ ] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
