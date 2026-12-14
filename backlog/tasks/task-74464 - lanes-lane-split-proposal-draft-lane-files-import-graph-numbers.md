---
id: TASK-74464
title: 'lanes: lane split proposal, draft lane files, import-graph numbers'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T19:38:00Z'
labels:
  - docs
  - research
milestone: m-10
dependencies: []
priority: high
ordinal: 68764000
card: "lanes"
branch: agent/lanes
lane: now
verified: U
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
  - "docs/research/lane-drafts/"
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked to split d.idle into session lanes (UI, bot, backend, coordinator) without a rewrite and wants every point of the plan checked against the code and the tool docs first. Consumer: lanetags and the lane pilot cards (lanemanifest, laneui-claude, lanedec-01..). Done when: the proposal names the lane boundaries with numbers a script reproduces, the plan corrections, the pilot and the open questions for the owner.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/research/lanes-proposal-2026-12-14.md gives lane path lists, file counts and the cross-lane import edges, each tagged V or U
- [ ] #2 python3 -I docs/research/lane-drafts/lanegraph.py reproduces the numbers from the draft manifest and reports zero unmatched files
- [ ] #3 The proposal has Plan corrections, Sources, How to run it and OPEN QUESTIONS FOR THE OWNER sections
- [ ] #4 Draft lane CLAUDE.md files and the coordinator runbook draft exist under docs/research/lane-drafts/
<!-- AC:END -->
