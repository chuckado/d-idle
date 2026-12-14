---
id: TASK-74475
title: 'lanedec-10: when the pilot starts, against the 2026-12-14 order of work and the Verify budget'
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
ordinal: 68775000
card: "lanedec-10"
branch: agent/lanedec-10
lane: waiting-owner
lane_note: "owner decision 10: when the pilot starts, against the 2026-12-14 order of work and the Verify budget"
verified: U
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 10 of the lane split, waiting for the owner. Question and recommendation: When does the lane pilot start? The 2026-12-14 order of work puts process changes last (after earned Act 1, the tester evening, earned Act 2, the away digest) and ties new code branches to the Verify column. Recommendation: the pilot's tooling cards are docs and tooling only and may start now; the pilot's ui cards are ordinary ui work already planned, so the pilot costs no extra code branch. Lanes 2 and 3 wait for the order of work. Evidence: docs/decisions.md Current truth: Order of work (owner popup 2026-12-14, review decision 1) and review decision 11 (daily merge budget tied to the Verify column). Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section OPEN QUESTIONS FOR THE OWNER, item 10). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [ ] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
