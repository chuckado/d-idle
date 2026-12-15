---
id: TASK-65219
title: 'quietpub: gaming-mode flag for the non-essential timers'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T21:12:00Z'
updated_date: '2026-12-15T21:07:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 64605000
card: "quietpub"
no_milestone: "owner decision 2026-12-11"
branch: agent/quiet-pub
lane: next
verified: U
evidence: "merged via queue #2981 (commit af6ba0a, 2026-12-11); not verified live"
owns:
  - "tools/gaming-mode"
  - "tools/gaming-mode_test.sh"
  - "tools/night-precheck.sh"
  - "tools/night-precheck_test.sh"
  - "docs/process/quiet-worker-gaming-mode.md"
exclusive: []
contracts: []
result: "tools/gaming-mode (on/off/status/dropins) with shell test and a night-precheck WARN row; drop-ins pass systemd-analyze verify but are not applied; not live-checked"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/gaming-mode on|off|status|dropins, shell test green
- [x] #2 night-precheck WARNs when the flag exists
<!-- AC:END -->
