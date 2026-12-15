---
id: TASK-65214
title: >-
  paladintools: ANDY_CLASS filter, Paladin start-by from measured hero time,
  seed and tree NO-GO lines for the drain
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T20:45:00Z'
updated_date: '2026-12-15T21:06:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 64604000
card: "paladintools"
branch: agent/paladintools
lane: next
verified: U
evidence: "merged via queue #2973 (commit b3ed772, 2026-12-11); not verified live"
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
  - "tools/night.sh"
  - "tools/night_test.sh"
exclusive: []
contracts: []
result: "ANDY_CLASS=paladin or sorceress filter, ANDY_HERO_PAL_MIN start-by (need = measured + 10) with a REFUSED line, NO-GO for unregistered seeds (andyrecert.sh), tree-for-the-label line and no 00:20 rule for Paladin in night.sh drain. Default dry output byte-identical with ample time. Offline shell tests only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ANDY_CLASS filter; default unchanged
- [x] #2 Paladin start-by from ANDY_HERO_PAL_MIN with REFUSED reason
- [x] #3 unregistered seed NO-GO; tree-for-the-label line in night.sh drain --dry
<!-- AC:END -->
