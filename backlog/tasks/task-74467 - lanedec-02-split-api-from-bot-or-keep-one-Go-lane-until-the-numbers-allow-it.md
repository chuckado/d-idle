---
id: TASK-74467
title: 'lanedec-02: split api from bot, or keep one Go lane until the numbers allow it'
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
ordinal: 68767000
card: "lanedec-02"
branch: agent/lanedec-02
lane: waiting-owner
lane_note: "owner decision 02: split api from bot, or keep one Go lane until the numbers allow it"
verified: U
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 02 of the lane split, waiting for the owner. Question and recommendation: Does the api lane get its own session at stage 2, or do api and bot stay one session lane with api as a stricter path class? Recommendation: decide at the pilot's go/no-go with fresh numbers; promote api to its own session when at least 60 % of the branches that touch it stay inside it for two weeks. Until then one Go lane. Evidence: Last 30 days: 121 of 311 branches that touch api stay inside it (39 %); api+bot is the most crossed seam (142 branches). Since the Flutter client landed (2026-12-11) 10 of 14 branches touching internal/watch Go were api only (71 %, small sample) and the web screen had 0 commits. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section OPEN QUESTIONS FOR THE OWNER, item 2). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [ ] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
