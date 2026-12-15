---
id: TASK-74468
title: 'lanedec-03: shared code: core is a protected path class, not a standing session'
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
ordinal: 68768000
card: "lanedec-03"
branch: agent/lanedec-03
verified: offline
result: "DECIDED. Core is a protected path class with no standing session: core files may ride along in another lane's card when owns: names them; a change of an exported name in a kernel package is its own lane-core card, one in flight. Knob files and plan tables belong to the lane of their content. Reason: core is not small and three quarters of its commits belong to another lane's change. Owner answered 2026-12-14 (popup, relayed by the coordinator): accepted the recommendation. Owner reviewed 2026-12-14 (one by one, relayed by the coordinator): KEPT: the core rule as written. The docs/decisions.md line is drafted in docs/research/lanes-decisions-lines-draft-2026-12-14.md for the owner to check; the coordinator files it (agents may not edit that file); box 2 stays open until it is filed. FILED 2026-12-14 by card lanesfile (TASK-74506): docs/decisions.md index line, approved by the owner as written."
evidence: "lanegraph.py: core 60 packages, 56,047 lines; internal/data imported by 53 packages outside core, internal/d2 by 52; 48 of 195 core commits in 30 days touch core only."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 03 of the lane split (answered by the owner on 2026-12-14, see result:). Question and recommendation: Who owns shared code (types, config, game reading)? The coordinator cannot (it never edits code). Recommendation: no standing core session. A core file may ride along in another lane's card when the card's owns: names it; a change of an exported name in a kernel package (fan-in 10 or more) is its own lane-core card, one in flight at a time. Knob files and plan tables that sit in core packages belong to the lane of their content (the manifest says so file by file). Evidence: Core is 60 packages and 56,047 lines, not small; internal/data is imported by 53 packages outside core, internal/d2 by 52, internal/env by 40. 195 commits in 30 days touched core and only 24 % of them touched nothing else: a core session would sit in the path of about five changes a day. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section 14, item 3). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [x] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
