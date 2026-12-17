---
id: TASK-71901
title: 'winfix5: link over an existing path refused by Lstat, not EEXIST'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T03:33:00Z'
labels:
  - bot
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 68715000
card: "winfix5"
no_milestone: "CI fix"
branch: agent/winfix5
lane: next
verified: U
owns:
  - "internal/didleupdate/extract.go"
  - "internal/didleupdate/extract_links_test.go"
exclusive: []
contracts: []
result: "symlink() now Lstat-checks the path before creating a link; test injects a failing symlink seam. Compile+vet for windows only; not run on Windows."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Lstat precheck before makeSymlink; test with failing symlink seam
<!-- AC:END -->
