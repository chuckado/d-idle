---
id: TASK-74465
title: 'lanetags: code lane labels in the closed scheme'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T19:38:00Z'
updated_date: '2026-12-14T20:11:00Z'
labels:
  - ops
  - chore
  - lane-ops
  - merged-not-verified
milestone: m-10
dependencies: []
priority: medium
ordinal: 68765000
card: "lanetags"
branch: agent/lanes
lane: now
verified: offline
result: "Seven lane-* labels added to backlog/config.yml and check.py (CODE_LANES in KNOWN); check.py fails two code lane labels on one card; new_task.py help names them; docs/backlog-howto.md has a Code lanes section and a table row. The planning lane: key is unchanged. python3 -I tools/backlog/test_check.py: 36 tests OK; python3 -I tools/backlog/check.py: 0 findings; backlog task list -l lane-ui --plain lists the tagged cards. Proposed scheme for the owner's review (decision lanedec-06); not verified live (tooling only)."
evidence: "tools/backlog/test_check.py test_code_lane_labels and test_config_yml_lists_the_closed_label_set pass; python3 -I tools/backlog/check.py prints backlog check: 0 finding(s)"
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
- [x] #1 backlog/config.yml and check.py KNOWN list the same labels (test_config_yml_lists_the_closed_label_set fails when they drift)
- [x] #2 check.py fails a card with two code lane labels and an unknown lane-* label; test_code_lane_labels covers both and the planning lane: key
- [x] #3 docs/backlog-howto.md section Code lanes tells a lane how to list its ready cards and that the label is not the lane: key
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
