---
id: TASK-74392
title: 'uigo3: Windows-safe mode assertions in the ui token and addr tests'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T20:06:00Z'
labels:
  - bot
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 68742000
card: "uigo3"
no_milestone: "main CI red: test-windows"
branch: agent/uigo3
lane: next
verified: U
owns:
  - "cmd/didlebundle/uiapp_test.go"
  - "cmd/didlebundle/uiaddr_test.go"
exclusive: []
result: "Mode assertions guarded with runtime.GOOS != windows; GOOS=windows go vet and the Linux tests pass; the Windows CI job itself not run here"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: test-windows failed because Windows reports 0666/0777 for files and folders. Done when: the mode checks run only off Windows. Production code keeps asking for 0600 and calls securePath (an ACL via icacls/setPrivateACL) on Windows already; the ACL itself is not asserted here.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tests skip the Unix 0600/0700 checks on Windows; go vet GOOS=windows clean
<!-- AC:END -->
