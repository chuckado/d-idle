---
id: TASK-74531
title: 'uiworkflow2: fix job-level runner context in ui-mac (didle-release.yml)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T04:44:00Z'
updated_date: '2026-12-15T05:53:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 68812000
card: "uiworkflow2"
branch: agent/uiworkflow2
lane: next
evidence: actionlint v1.7.12 (module cache) flags the old file and passes the fixed one
verified: U
owns:
  - ".github/workflows/didle-release.yml"
exclusive: []
contracts: []
result: "fixed: FLUTTER_ROOT set inside the step from RUNNER_TEMP; actionlint clean; not run in CI."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui-mac no longer uses the runner context at job level; actionlint clean on the workflow
<!-- AC:END -->
