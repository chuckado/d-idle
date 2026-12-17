---
id: TASK-69103
title: 'nightfix: detach the night starts, three timers, morning arm and out'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T23:55:00Z'
updated_date: '2026-12-15T21:10:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 68701000
card: "nightfix"
branch: agent/nightfix
lane: next
verified: U
evidence: "merged via queue #3008 (commit 4d25610, 2026-12-12); not verified live"
result: "night.sh soak and drain --go start detached (setsid+nohup, log in ~/.cache/tick, sleep smoke test: child survived parent shell, listed by agentreap, reaped); new night.sh stop; precheck default timers include d2-gate-measure; morning.sh prints arm tapskip per seed; sheet and morning-after fixed (--out, ANDY_CLASS, 00:05 check, gaming response, 6112 confound, 0.1.6 bundle stand-in). Offline, no live night, not verified live"
owns:
  - "tools/night.sh"
  - "tools/night-precheck.sh"
  - "tools/night-precheck_test.sh"
  - "tools/morning.sh"
  - "docs/process/night-final-sheet-2026-12-11.md"
  - "docs/process/morning-after-2026-12-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 soak/drain --go start detached; night.sh stop
- [x] #2 precheck covers d2-gate-measure.timer
- [x] #3 sheet: --out, ANDY_CLASS, 00:05 check, gaming response, 6112 confound
<!-- AC:END -->
