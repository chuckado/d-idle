---
id: TASK-74465
title: "lanetags: code lane labels in the closed scheme"
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T19:38:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 68765000
card: "lanetags"
branch: agent/lanes
lane: now
verified: U
owns:
  - "backlog/config.yml"
  - "tools/backlog/check.py"
  - "tools/backlog/test_check.py"
  - "tools/backlog/new_task.py"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner wants every task tagged by code lane so each lane session pulls its own cards; the existing lane: key means planning lane and must keep its meaning. Done when: the seven lane-* labels are in the closed set, check.py refuses two on one card, and the howto says how a lane lists its cards.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 backlog/config.yml and check.py KNOWN list the same labels (test_config_yml_lists_the_closed_label_set fails when they drift)
- [ ] #2 check.py fails a card with two code lane labels and an unknown lane-* label; test_code_lane_labels covers both and the planning lane: key
- [ ] #3 docs/backlog-howto.md section Code lanes tells a lane how to list its ready cards and that the label is not the lane: key
<!-- AC:END -->
