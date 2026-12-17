---
id: TASK-59901
title: >-
  nighttools: parametrized soak launcher and night-state aware
  night.sh/morning.sh for the 12-12 night
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T15:10:00Z'
updated_date: '2026-12-15T20:59:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 59502000
card: "nighttools"
branch: agent/nighttools
lane: next
verified: U
evidence: "merged via queue #2922 (commit f3de004, 2026-12-11); not verified live"
result: "Soak launcher parametrized (tools/linuxsoak-launch.sh), night.sh/morning.sh keyed to the night state, sheet rewritten for 00:00-08:30; tests and dry runs only, not verified live."
owns:
  - "tools/linuxsoak-launch.sh"
  - "tools/linuxsoak-launch_test.sh"
  - "tools/night.sh"
  - "tools/night_test.sh"
  - "tools/morning.sh"
  - "tools/morning_test.sh"
  - "docs/process/night-2026-12-11-commands.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 launch.sh parametrized, refuses stale run folders
- [x] #2 night.sh and morning.sh use the night state and nightrun
- [x] #3 command sheet rewritten for 00:00-08:30
<!-- AC:END -->
