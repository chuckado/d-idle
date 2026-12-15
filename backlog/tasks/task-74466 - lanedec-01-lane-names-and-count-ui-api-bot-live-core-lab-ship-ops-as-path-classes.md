---
id: TASK-74466
title: 'lanedec-01: lane names and count: ui, api, bot live; core, lab, ship, ops as path classes'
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
ordinal: 68766000
card: "lanedec-01"
branch: agent/lanedec-01
verified: offline
result: "DECIDED. Three session lanes ui, api, bot; core, lab, ship, ops are path classes with no session of their own (lab and release are not lanes). Reason: the code already holds that layering and only the ui is separable today. Owner answered 2026-12-14 (popup, relayed by the coordinator): accepted the recommendation. Owner reviewed 2026-12-14 (one by one, relayed by the coordinator): KEPT, as a FIRST REVISION, NOT PERMANENT: ui, api and bot each get a session and core is shared with no session; the lane list is expected to change as the pilot and the areas work report. Amended the same day by decision 12: the lab is a fourth session lane (lead only), release stays a category; so the session lanes are ui, api, bot, lab. The docs/decisions.md line is drafted in docs/research/lanes-decisions-lines-draft-2026-12-14.md for the owner to check; the coordinator files it (agents may not edit that file); box 2 stays open until it is filed. FILED 2026-12-14 by card lanesfile (TASK-74506): docs/decisions.md index line, approved by the owner as written."
evidence: "lanegraph.py on main 609a844c8: 0 unmatched files, 10 layering violations among internal/ packages, 1,127 of 1,499 code branches of 30 days stay in one class when core may ride along."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 01 of the lane split (answered by the owner on 2026-12-14, see result:). Question and recommendation: Which lanes exist? Recommendation: three session lanes (ui = the Flutter client; api = the HTTP and SSE layer the UI calls, the owner's backend; bot = play logic) and four path classes that get no session of their own (core, lab, ship, ops). The manifest classifies every tracked file now, so the numbers keep coming, but only ui gets a session until the pilot passes. Evidence: lanegraph.py on main 609a844c8: 17,948 files all matched; 285 Go packages; 10 import edges break the layering core < bot < api; 75 % of 1,499 code branches of the last 30 days stay in one lane (core may ride along). Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section 14, item 1). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [x] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
