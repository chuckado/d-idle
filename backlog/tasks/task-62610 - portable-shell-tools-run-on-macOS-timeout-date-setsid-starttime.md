---
id: TASK-62610
title: 'portable: shell tools run on macOS (timeout, date, setsid, starttime)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T17:46:00Z'
updated_date: '2026-12-15T21:02:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 62602000
card: "portable"
no_milestone: "tooling"
branch: agent/portable
lane: next
verified: U
evidence: "merged via queue #2943 (commit b760884, 2026-12-11); not verified live"
owns:
  - "tools/lib/portable.sh"
  - "tools/lib/portable_test.sh"
  - "tools/agentrun.sh"
  - "tools/agentrun_test.sh"
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/stallwatch.sh"
  - "tools/provingground/stallwatch_test.sh"
  - "tools/night.sh"
  - "tools/night_test.sh"
  - "tools/morning.sh"
  - "tools/morning_test.sh"
  - "tools/linuxsoak-launch.sh"
  - "tools/linuxsoak-launch_test.sh"
exclusive: []
contracts: []
result: "tools/lib/portable.sh (pt_timeout, pt_date, pt_setsid, pt_starttime, pt_nproc; GNU first, perl/python3 fallback) used by agentrun, andyrecert, stallwatch, night, morning, linuxsoak-launch. Shell tests pass on Linux and the Mac mini; no game, hash-neutral; no real drain run on macOS."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Mac drain and race run failed on missing timeout, date -d and setsid. Done when: the helper tests and the existing shell tests pass on the worker host and the Mac mini.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/lib/portable.sh helpers tested on Linux and macOS
- [x] #2 agentrun, andyrecert, stallwatch, night, morning, linuxsoak-launch use them; Linux behaviour unchanged
<!-- AC:END -->
