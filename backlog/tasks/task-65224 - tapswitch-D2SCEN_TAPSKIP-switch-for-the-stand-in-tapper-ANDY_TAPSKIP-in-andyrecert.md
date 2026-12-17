---
id: TASK-65224
title: >-
  tapswitch: D2SCEN_TAPSKIP switch for the stand-in tapper, ANDY_TAPSKIP in
  andyrecert
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T21:23:00Z'
updated_date: '2026-12-15T21:07:00Z'
labels:
  - bot
  - bot-fix
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 64605000
card: "tapswitch"
branch: agent/tapswitch
lane: next
verified: U
evidence: "merged via queue #2985 (commit c8d7589, 2026-12-11); not verified live"
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "cmd/d2scenario/run.go"
  - "tools/provingground/andyrecert.sh"
  - "docs/process/night-2026-12-11-commands.md"
exclusive: []
contracts: []
result: "Harness only. D2SCEN_TAPSKIP (unset=2 parks, 0=never skip optional quests, N=after N; invalid=error naming the variable), effective value logged in the taps log; andyrecert.sh ANDY_TAPSKIP exported as it and written as a tapskip line in RUN.txt; docs paragraph in night-2026-12-11-commands. Tests TestTapSkipFromEnv, TestTapperSkipSwitch. Not verified live. Hash-neutral."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 D2SCEN_TAPSKIP unset=2, 0=never, N, invalid=error
- [x] #2 andyrecert ANDY_TAPSKIP exported and recorded in RUN.txt
<!-- AC:END -->
