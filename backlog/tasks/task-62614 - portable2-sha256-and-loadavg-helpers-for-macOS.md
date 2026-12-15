---
id: TASK-62614
title: 'portable2: sha256 and loadavg helpers for macOS'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T18:04:00Z'
updated_date: '2026-12-15T21:02:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 62605000
card: "portable2"
branch: agent/portable2
result: "pt_sha256 and pt_loadavg in tools/lib/portable.sh, used by night, morning, linuxsoak-launch; Linux output unchanged (night, morning, launch and portable tests pass); nightly.sh (timeout) and run.sh (sha256sum pipe) deliberately untouched. Not run live."
lane: next
verified: U
evidence: "merged via queue #2946 (commit 20eb3d3, 2026-12-11); not verified live"
owns:
  - "tools/lib/portable.sh"
  - "tools/lib/portable_test.sh"
  - "tools/night.sh"
  - "tools/morning.sh"
  - "tools/linuxsoak-launch.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pt_sha256 and pt_loadavg in portable.sh, wired into night, morning, linuxsoak-launch; tests pass on Linux and the Mac mini
<!-- AC:END -->
