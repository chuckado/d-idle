---
id: TASK-71912
title: 'evidmask: updatedrill evidence emits HOME not masked user dir'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T04:35:00Z'
updated_date: '2026-12-15T21:15:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: medium
ordinal: 68717000
card: "evidmask"
no_milestone: "small tool fix"
branch: agent/evidmask
result: "home paths now $HOME / %USERPROFILE% in doc and embedded paste; new paths test fails on old tool, passes on new; not verified live"
lane: next
verified: U
evidence: "merged via queue #3064 (commit 8f84476, 2026-12-12); not verified live"
owns:
  - "tools/updatedrill-evidence.sh"
  - "tools/updatedrill-evidence_test.sh"
  - "docs/process/update-drill-neo.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 home paths emitted as HOME / USERPROFILE, tests fail on old tool
<!-- AC:END -->
