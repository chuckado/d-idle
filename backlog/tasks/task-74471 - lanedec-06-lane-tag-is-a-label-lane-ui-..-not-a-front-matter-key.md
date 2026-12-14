---
id: TASK-74471
title: 'lanedec-06: lane tag is a label (lane-ui ..), not a front matter key'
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
ordinal: 68771000
card: "lanedec-06"
branch: agent/lanedec-06
lane: waiting-owner
lane_note: "owner decision 06: lane tag is a label (lane-ui ..), not a front matter key"
verified: U
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 06 of the lane split, waiting for the owner. Question and recommendation: Label or key for the code lane? Recommendation: a label family lane-ui, lane-api, lane-bot, lane-core, lane-lab, lane-ship, lane-ops (card lanetags implements it on branch agent/lanes for review). The existing lane: key keeps meaning planning lane. Evidence: backlog task list has -l/--labels and --ready, and no filter for custom keys (backlog task list --help, 1.55.3); the web board filters labels too. check.py fails two lane labels on one card (test_code_lane_labels). Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section OPEN QUESTIONS FOR THE OWNER, item 6). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [ ] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
