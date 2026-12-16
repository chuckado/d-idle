---
id: TASK-74592
title: >-
  runnertoday: lab-mac-runner.md section 'What actually runs today' (quick
  runner path, start/stop/check/restart, incidents)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T04:06:00Z'
updated_date: '2026-12-16T04:21:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 68848000
card: "runnertoday"
no_milestone: "ops doc follow-up"
branch: agent/runnertoday
lane: next
verified: U
result: "Docs only: section 'What actually runs today' added to docs/process/lab-mac-runner.md from the coordinator's report; not verified live."
evidence: "go run ./cmd/leakcheck -mode fail; tools/preflight-local.sh"
owns:
  - "docs/process/lab-mac-runner.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator request 2026-12-15 (didle-coordinator). Done when the doc matches what ran for didle-v0.1.10 ui-mac.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Section 'What actually runs today' added: setup facts, start/stop/check/restart after reboot, three incidents, hardened scripts remain the upgrade path
- [x] #2 No real hostname; leakcheck 0 hits; preflight clean
- [x] #3 result and evidence filled
<!-- AC:END -->
