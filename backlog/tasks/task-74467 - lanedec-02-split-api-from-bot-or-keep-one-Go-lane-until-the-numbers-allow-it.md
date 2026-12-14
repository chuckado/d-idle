---
id: TASK-74467
title: 'lanedec-02: split api from bot, or keep one Go lane until the numbers allow it'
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
ordinal: 68767000
card: "lanedec-02"
branch: agent/lanedec-02
verified: offline
result: "DECIDED. Not split now: whether api gets its own session is decided after the ui pilot, with the pilot-window numbers (rule of thumb: 60 % of api branches staying inside api for two weeks). Reason: api and bot is the most crossed seam today. Owner answered 2026-12-14 (popup, relayed by the coordinator): accepted the recommendation. Owner reviewed 2026-12-14 (one by one, relayed by the coordinator): KEPT: the api and bot split is decided after the pilot. The docs/decisions.md line is drafted in docs/research/lanes-decisions-lines-draft-2026-12-14.md for the owner to check; the coordinator files it (agents may not edit that file); box 2 stays open until it is filed. FILED 2026-12-14 by card lanesfile (TASK-74506): docs/decisions.md index line, approved by the owner as written."
evidence: "lanegraph.py section 6: 121 of 311 branches that touch api stay inside it; api+bot 142 branches in 30 days; 10 of 14 since 2026-12-11."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 02 of the lane split (answered by the owner on 2026-12-14, see result:). Question and recommendation: Does the api lane get its own session at stage 2, or do api and bot stay one session lane with api as a stricter path class? Recommendation: decide at the pilot's go/no-go with fresh numbers; promote api to its own session when at least 60 % of the branches that touch it stay inside it for two weeks. Until then one Go lane. Evidence: Last 30 days: 121 of 311 branches that touch api stay inside it (39 %); api+bot is the most crossed seam (142 branches). Since the Flutter client landed (2026-12-11) 10 of 14 branches touching internal/watch Go were api only (71 %, small sample) and the web screen had 0 commits. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section 14, item 2). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [x] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
