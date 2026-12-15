---
id: TASK-30511
title: 'act2m4: first earned Paladin Act 2 runs on the M4 (launcher, reading guide)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T16:19:00Z'
updated_date: '2026-12-15T20:43:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 29401000
card: "act2m4"
branch: agent/act2m4
lane: next
verified: U
evidence: "merged via queue #2694 (commit 68f6642, 2026-12-10); not verified live"
owns:
  - "docs/probes/act2-earned-m4-2026-12-10.md"
exclusive: []
contracts: []
result: "Launcher ~/.cache/act2m4/launch.sh armed 2026-12-10 (waits for both 0.1.6 macOS soaks, not before 17:06 EST); runs not started yet, so no Act 2 result. Dry run only, not verified live. Old M4 engine d7e6d776: label old-engine."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner wants the first earned Paladin Act 2 readings on the M4 after the soaks. Done when: the launcher is armed and the read commands are written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Launcher armed: waits for both macOS soaks, then starts level.fresh-act2 2800 and nostaffx 3800/3801 on the M4
- [x] #2 Read commands in docs/probes/act2-earned-m4-2026-12-10.md
<!-- AC:END -->
