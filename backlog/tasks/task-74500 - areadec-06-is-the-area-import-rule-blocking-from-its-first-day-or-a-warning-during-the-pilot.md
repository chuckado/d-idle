---
id: TASK-74500
title: >-
  areadec-06: is the area import rule blocking from its first day, or a warning
  during the pilot
status: Done
assignee:
  - user
created_date: '2026-12-14T20:24:00Z'
updated_date: '2026-12-15T04:34:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68800000
card: "areadec-06"
branch: agent/board-20261214d
lane: next
lane_note: "decided 2026-12-14 (owner popup): blocking now"
verified: U
result: "Owner popup 2026-12-14: the area import rule for bot/vault is BLOCKING from its first day (recommended option). No decisions.md entry needed: the rule and its failure text land with card areavault-rules; the proposal section 6 holds the reasoning."
evidence: "owner popup answer, coordinator session 2026-12-14"
owns:
  - "docs/research/areas-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: OPEN, waits for the owner. Question: card areavault-rules adds a Go test that fails when a new import edge crosses the closed area bot/vault. It runs in the whole-repo go test, so the merge queue refuses such a branch from the day it lands. The lanes plan keeps its lane-wide import ratchet off until the ui pilot says go. Recommendation: blocking now for this one area. Reason: the area is clean today (8 listed edges, 0 unlisted), the rule is narrow (one area of ten packages), the failure text names the edge and the three ways out, and a warning nobody reads would not tell us whether the rule costs anything. If the owner prefers a warning: the test gets an environment switch and the pilot record counts the warnings. Evidence: proposal section 6. Done when: the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [x] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
