---
id: TASK-74488
title: 'laneq: merge queue: a ui-only class and a per-lane red hold (ops repo)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T19:47:00Z'
labels:
  - ops
  - research
  - lane-ops
milestone: m-10
dependencies:
  - TASK-74484
  - TASK-74504
priority: low
ordinal: 68788000
card: "laneq"
branch: agent/laneq
lane: later
verified: U
owns:
  - "docs/process/lane-queue-plan.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: placeholder. The queue is serial and a red main holds every entry; with lanes a red ui job should not hold a bot merge, and a ui-only branch should run the ui gates instead of the whole-repo Go gates. The queue lives in the private ops repo, so this card only writes the plan; the change itself is an ops card. Consumer: the ops card that changes merge_classify and red_hold. ENTRY CRITERIA (do not start before all hold): the ui pilot record (card uipilot) says go; the ui job has been green for two weeks and the owner promoted it to required. Step: the plan doc with the classify rule, the hold rule and the tests. Rollback: git revert of the merge commit; nothing else depends on it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The plan names the classify rule for ui-only diffs and the gate command the worker runs for them
- [ ] #2 It says which red verdicts hold which lanes and how the fix-red lane behaves per lane
<!-- AC:END -->
