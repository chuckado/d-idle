---
id: TASK-74307
title: 'soakmerc: merc tripwire counts a dead merc as hired, waiver switch'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T13:55:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 68719000
card: "soakmerc"
branch: agent/soakmerc
lane: next
verified: U
evidence: "merged via queue #3080 (commit dea7d3f, 2026-12-12); not verified live"
owns:
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
exclusive: []
contracts: []
result: "tools/macsoak_test.sh passes offline (mrdead fails on old code); SOAK_MERC_TRIPWIRE=0 waiver; not run on a live soak"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 dead merc after hire does not trip
- [x] #2 SOAK_MERC_TRIPWIRE=0 waives
- [x] #3 never hired still trips
<!-- AC:END -->
