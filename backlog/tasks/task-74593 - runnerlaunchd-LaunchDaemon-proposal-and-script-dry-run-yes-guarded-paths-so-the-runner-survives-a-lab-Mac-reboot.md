---
id: TASK-74593
title: >-
  runnerlaunchd: LaunchDaemon proposal and script (--dry-run, --yes, guarded
  paths) so the runner survives a lab Mac reboot
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T04:06:00Z'
updated_date: '2026-12-16T05:19:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 68849000
card: "runnerlaunchd"
no_milestone: "ops follow-up"
branch: agent/runnerlaunchd
lane: next
verified: U
owns:
  - "docs/process/lab-mac-runner-launchd.md"
  - "tools/lab-mac-runner-launchd.sh"
  - "tools/lab-mac-runner-launchd_test.sh"
  - "tools/ci/scripts.sh"
  - "docs/process/lab-mac-runner.md"
exclusive: []
contracts: []
result: "proposal and script, offline tests only, not run on the Mac"
evidence: "bash tools/lab-mac-runner-launchd_test.sh (ok, shellcheck clean); lab-mac-runner-setup_test.sh and remove_test.sh; tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator request 2026-12-15 item 2. Owner runs it. Start after runnertoday.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc and script with --dry-run, --yes, guarded paths; nothing runs on the Mac
- [x] #2 Offline shell test and shellcheck clean; preflight clean
- [x] #3 result and evidence filled
<!-- AC:END -->
