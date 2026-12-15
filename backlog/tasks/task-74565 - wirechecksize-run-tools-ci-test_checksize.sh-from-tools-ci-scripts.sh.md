---
id: TASK-74565
title: 'wirechecksize: run tools/ci/test_checksize.sh from tools/ci/scripts.sh'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T18:59:00Z'
updated_date: '2026-12-15T22:42:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68833000
card: "wirechecksize"
no_milestone: "ops lane chore"
branch: agent/wirechecksize
lane: next
verified: U
evidence: "merged via queue #3345 (commit c33713e, 2026-12-15); not verified live"
owns:
  - "tools/ci/scripts.sh"
  - "tools/ci/test_checksize.sh"
exclusive: []
contracts: []
result: "scripts.sh runs test_checksize.sh (prints ok: checksize); merged, not verified live (offline CI chore)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of TASK-74564 backlogsize. The test exists but is not run by CI. Done when scripts.sh calls it and it passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/scripts.sh runs tools/ci/test_checksize.sh and the suite passes
<!-- AC:END -->
