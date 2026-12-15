---
id: TASK-74313
title: 'nightharden: drain circuit breaker, VOID label, tables pre-warm'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T14:28:00Z'
updated_date: '2026-12-15T21:17:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 68720000
card: "nightharden"
no_milestone: "night tooling, hash-neutral"
branch: agent/nightharden
lane: next
verified: U
evidence: "merged via queue #3094 (commit ed25cf5, 2026-12-12); not verified live"
result: "Shell tests only (andyrecert_drain_test, morning_test, night_test), no drain or game started. Breaker: ANDY_BREAKER_N=3 fast failures within ANDY_BREAKER_MIN=10 min open BREAKER, VOID rows leave the seed reusable; morning prints VOID in words; night drain --go pre-warms tables (ANDY_PREWARM=0 skips). Hash-neutral (S: shell only). Not verified live."
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
  - "tools/morning.sh"
  - "tools/morning_test.sh"
  - "tools/night.sh"
  - "tools/night_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 andyrecert drain circuit breaker (ANDY_BREAKER_N/MIN), VOID rows reusable
- [x] #2 morning.sh labels VOID in words
- [x] #3 night.sh drain --go tables pre-warm (ANDY_PREWARM=0 skips)
- [x] #4 shell tests added
<!-- AC:END -->
