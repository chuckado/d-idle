---
id: TASK-74487
title: 'lane3-bot: lane 3 entry: bot lane session and the core ride-along rule'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T19:46:00Z'
labels:
  - docs
  - chore
  - lane-bot
milestone: m-10
dependencies:
  - TASK-74486
  - TASK-74468
  - TASK-74485
  - TASK-74484
priority: low
ordinal: 68787000
card: "lane3-bot"
branch: agent/lane3-bot
lane: later
verified: U
owns:
  - "lanes/bot/"
  - "lanes/core/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: placeholder for the third lane and for the core rule. ENTRY CRITERIA (do not start before all hold): the ui pilot record (card uipilot) says go; lane 2 has its own go record; decision lanedec-03 is answered; the import ratchet (laneimports) is on main; a count of cmd/d2bot wire files by the lane that changes them exists (that directory is where bot and api meet: 82 commits in 30 days touched it together with internal/watch). Step when it starts: lanes/bot/CLAUDE.md and lanes/core/CLAUDE.md from the drafts, the core kernel list in tools/lanes/, the exclusive resource for kernel cards. Rollback: git revert of the merge commit; nothing else depends on it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The entry criteria are quoted in result: with the number or commit that meets each
- [ ] #2 lanes/bot/CLAUDE.md and lanes/core/CLAUDE.md exist, 80 lines or fewer each
<!-- AC:END -->
