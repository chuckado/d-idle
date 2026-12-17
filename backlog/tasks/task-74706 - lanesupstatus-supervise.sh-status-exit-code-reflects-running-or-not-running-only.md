---
id: TASK-74706
title: >-
  lanesupstatus: supervise.sh status exit code reflects running or not running
  only
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T00:41:00Z'
updated_date: '2026-12-17T01:03:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: medium
ordinal: 68928000
card: "lanesupstatus"
no_milestone: "ops tooling bug"
branch: agent/lanesupstatus
lane: next
verified: U
result: "status exit code is loop_alive only (0 running, 1 not; all-lanes status 0); merged, not verified live, no live loop touched"
evidence: "bash tools/lanes/supervise_test.sh -> ok (new cases: no supervisor line, empty and missing handoff, stopped lane, all-lanes)"
owns:
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator report 2026-12-16: 'status api' prints running but exits 1 because the last command (grep ' supervisor(' on the handoff) returns 1 when no line matches; labctl reads the exit code. Done when status's exit code depends only on loop_alive. No change to live loops.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 status <lane> exits 0 when running and 1 when not running, even when the handoff file has no supervisor line
- [x] #2 supervise_test.sh covers both cases (running with empty handoff, not running)
- [x] #3 tools/preflight-local.sh clean
<!-- AC:END -->
