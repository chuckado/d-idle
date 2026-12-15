---
id: TASK-59503
title: 'sockpath: short run dir for long temp paths, report names, tray test'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T14:42:00Z'
updated_date: '2026-12-15T20:58:00Z'
labels:
  - container
  - bug
milestone: m-23
dependencies: []
priority: medium
ordinal: 58401000
result: "Product fix (RunDir falls back to a short /tmp dir when the socket path would exceed the limit) plus test fixes; verified offline on the worker host under a long TMPDIR, not live."
card: "sockpath"
branch: agent/sockpath
lane: next
verified: U
evidence: "merged via queue #2916 (commit 5f87e9b, 2026-12-11); not verified live"
owns:
  - "cmd/didlebundle"
  - "deploy/d2d-container"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didlebundle and d2d-container tests pass under a long TMPDIR
<!-- AC:END -->
