---
id: TASK-69131
title: 'winfix4: skip Windows-only symlink tests in the extractor test files'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T02:29:00Z'
labels:
  - d2d
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 68714000
card: "winfix4"
no_milestone: "fix-forward for red Windows CI on main"
branch: agent/winfix4
lane: next
verified: U
owns:
  - "internal/didleupdate/extract_links_test.go"
  - "internal/didleupdate/extract_links_adv_test.go"
exclusive: []
contracts: []
result: "Test-only: symlink-creating subtests skip on Windows; refusal cases that create no link still run there. GOOS=windows vet and test -c clean, Linux tests pass. Windows execution NOT run (no Windows host access from here)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Skip only the symlink-creating subtests on Windows; fix-forward of main CI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Windows go vet and test -c of internal/didleupdate build
- [x] #2 Linux go test of didleupdate and didlebundle passes
- [x] #3 Refusal assertions that need no link creation still run on Windows
<!-- AC:END -->
