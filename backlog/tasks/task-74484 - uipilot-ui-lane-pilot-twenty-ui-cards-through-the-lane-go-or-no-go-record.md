---
id: TASK-74484
title: 'uipilot: ui lane pilot: twenty ui cards through the lane, go or no-go record'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-14T19:46:00Z'
labels:
  - docs
  - probe
  - lane-ui
milestone: m-10
dependencies:
  - TASK-74479
  - TASK-74477
  - TASK-74480
  - TASK-74482
  - TASK-74483
  - TASK-74475
  - TASK-74476
priority: medium
ordinal: 68784000
card: "uipilot"
branch: agent/uipilot
lane: next
verify: live
verified: U
controls: TODO
owns:
  - "docs/probes/lane-pilot-ui.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the layout is proved on one lane before anything else moves. Step: run the ui lane as designed (one lead session in a lane worktree linked with --lane ui, cards pulled with backlog task list -l lane-ui --ready, one agent/<card> branch per card, the coordinator queues) until twenty ui cards are merged over at least three days, with at least two lane session restarts and one ui card that waited on an api card, then write docs/probes/lane-pilot-ui.md with the go/no-go table of the proposal (section Pilot). Nothing outside ui/ and the pilot's own tooling moves while it runs. Rollback: git revert of the merge commit; nothing else depends on it. Green checks: the merge queue's own gates for each of the twenty branches; tools/preflight-local.sh for the record. Done when: the record says go or no-go for each criterion with its number and the owner has read it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Twenty ui cards carrying lane-ui merged through the queue over at least three days; the record lists each with its branch, merge commit and CI verdict
- [ ] #2 The record gives the numbers of the go/no-go table: lane-escape WARN count, cards that needed an api card first and their wait, ui job verdicts, main red minutes caused by a pilot merge, lane session restarts and what the restart read
- [ ] #3 The record re-runs tools/lanes/check.py and the lanegraph numbers for the pilot window and says what the api and bot numbers were
<!-- AC:END -->
