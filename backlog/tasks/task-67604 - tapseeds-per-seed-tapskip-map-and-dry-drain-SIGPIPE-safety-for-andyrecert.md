---
id: TASK-67604
title: 'tapseeds: per-seed tapskip map and dry-drain SIGPIPE safety for andyrecert'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T22:29:00Z'
updated_date: '2026-12-15T21:09:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 67601000
card: "tapseeds"
branch: agent/tapseeds
lane: next
verified: U
evidence: "merged via queue #2996 (commit b032017, 2026-12-11); not verified live"
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
exclusive: []
contracts: []
result: "ANDY_TAPSKIP_SEEDS per-seed map and dry-drain SIGPIPE trap; offline tests pass (andyrecert_drain_test.sh, night_test.sh, stallwatch_test.sh); not run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ANDY_TAPSKIP_SEEDS per-seed map with precedence and invalid refusal
- [x] #2 drain --dry piped to head leaves no claim dirs
<!-- AC:END -->
