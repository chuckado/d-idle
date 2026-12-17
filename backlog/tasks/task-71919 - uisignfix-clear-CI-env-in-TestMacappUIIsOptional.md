---
id: TASK-71919
title: 'uisignfix: clear CI env in TestMacappUIIsOptional'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T04:57:00Z'
labels:
  - ops
  - bug
  - lane-ship
milestone: m-23
dependencies: []
priority: medium
ordinal: 68717000
card: "uisignfix"
branch: agent/uisignfix
lane: next
verified: U
result: "test now clears CI and GITHUB_ACTIONS; old body fails and new passes with CI=true on the worker host; not live"
owns:
  - "cmd/didlepack/ui_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestMacappUIIsOptional passes with CI=true GITHUB_ACTIONS=true
<!-- AC:END -->
