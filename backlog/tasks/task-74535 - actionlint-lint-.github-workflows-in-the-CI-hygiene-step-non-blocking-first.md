---
id: TASK-74535
title: 'actionlint: lint .github/workflows in the CI hygiene step (non-blocking first)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T04:55:00Z'
updated_date: '2026-12-15T05:23:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 68813000
card: "actionlint"
branch: agent/actionlint
lane: next
evidence: "2026-12-14 didle-release.yml: runner context in job-level env parsed as YAML but GitHub rejected it"
verified: U
owns:
  - "tools/ci/check.sh"
  - "tools/ci/actionlint.sh"
  - "tools/ci/test_actionlint.sh"
  - "tools/ci/scripts.sh"
exclusive: []
contracts: []
result: "Added tools/ci/actionlint.sh (WARN-only, skips without a binary) called from check.sh, plus test_actionlint.sh wired into scripts.sh. actionlint (module-cache build, v1.7.12 per the uiworkflow2 worker) is clean today on all 7 workflow files with shellcheck/pyflakes off. Flip to blocking (ACTIONLINT_STRICT=1 in check.sh) once CI has a pinned binary; not run in CI yet. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/actionlint.sh lints .github/workflows, WARN-and-skip without a binary, no go.mod change
- [x] #2 check.sh hygiene calls it (WARN on findings, non-blocking)
- [x] #3 tools/ci/test_actionlint.sh: job-level runner-context fixture flagged, fixed one clean; wired into scripts.sh
<!-- AC:END -->
