---
id: TASK-74466
title: 'lanedec-01: lane names and count: ui, api, bot live; core, lab, ship, ops as path classes'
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
ordinal: 68766000
card: "lanedec-01"
branch: agent/lanedec-01
lane: waiting-owner
lane_note: "owner decision 01: lane names and count: ui, api, bot live; core, lab, ship, ops as path classes"
verified: U
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 01 of the lane split, waiting for the owner. Question and recommendation: Which lanes exist? Recommendation: three session lanes (ui = the Flutter client; api = the HTTP and SSE layer the UI calls, the owner's backend; bot = play logic) and four path classes that get no session of their own (core, lab, ship, ops). The manifest classifies every tracked file now, so the numbers keep coming, but only ui gets a session until the pilot passes. Evidence: lanegraph.py on main 609a844c8: 17,948 files all matched; 285 Go packages; 10 import edges break the layering core < bot < api; 75 % of 1,499 code branches of the last 30 days stay in one lane (core may ride along). Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section OPEN QUESTIONS FOR THE OWNER, item 1). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [ ] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
