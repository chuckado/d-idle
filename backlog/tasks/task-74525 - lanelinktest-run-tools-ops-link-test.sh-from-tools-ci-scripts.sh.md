---
id: TASK-74525
title: 'lanelinktest: run tools/ops-link-test.sh from tools/ci/scripts.sh'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T03:28:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 68807000
card: "lanelinktest"
branch: agent/lanelinktest
lane: next
verified: U
partial: true
partial_reason: "card created ahead of the work; not started"
result: "not started: card created ahead of the work"
owns:
  - "tools/ci/scripts.sh"
exclusive: []
contracts: []
updated_date: '2026-12-15 03:58'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: card lanelink added tools/ops-link-test.sh (ops.sh link --lane) but nothing runs it in CI. Step: add a bash tools/ops-link-test.sh line to tools/ci/scripts.sh in the existing style. Rollback: git revert of the merge commit.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/ci/scripts.sh runs tools/ops-link-test.sh and fails the step when it fails
- [ ] #2 tools/ci/scripts.sh passes with the test included
<!-- AC:END -->
