---
id: TASK-74500
title: 'areadec-06: is the area import rule blocking from its first day, or a warning during the pilot'
status: Proposed
assignee:
  - user
created_date: '2026-12-14T20:24:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68800000
card: "areadec-06"
branch: agent/areadec-06
lane: waiting-owner
lane_note: "owner decision: area import rule blocking or warning during the pilot"
verified: U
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
- [ ] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [ ] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
