---
id: TASK-74525
title: 'lanelinktest: run tools/ops-link-test.sh from tools/ci/scripts.sh'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T03:28:00Z'
updated_date: '2026-12-15T22:39:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 68807000
card: "lanelinktest"
branch: agent/cicheck
lane: next
verified: offline
result: "merged, offline only: tools/ci/scripts.sh runs tools/ops-link-test.sh and fails the step on failure"
evidence: "bash tools/ci/scripts.sh exit 0 with the test included"
owns:
  - "tools/ci/scripts.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: card lanelink added tools/ops-link-test.sh (ops.sh link --lane) but nothing runs it in CI. Step: add a bash tools/ops-link-test.sh line to tools/ci/scripts.sh in the existing style. Rollback: git revert of the merge commit.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/scripts.sh runs tools/ops-link-test.sh and fails the step when it fails
- [x] #2 tools/ci/scripts.sh passes with the test included
<!-- AC:END -->
