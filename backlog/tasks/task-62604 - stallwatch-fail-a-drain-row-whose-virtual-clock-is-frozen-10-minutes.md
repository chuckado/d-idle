---
id: TASK-62604
title: 'stallfreeze: fail a drain row whose virtual clock is frozen 10 minutes'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T17:03:00Z'
updated_date: '2026-12-15T21:01:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 62601000
card: "stallfreeze"
no_milestone: "tooling"
branch: agent/stallwatch
lane: next
verified: U
evidence: "merged via queue #2937 (commit a1294fb, 2026-12-11); not verified live"
owns:
  - "tools/provingground/stallwatch.sh"
  - "tools/provingground/stallwatch_test.sh"
  - "tools/provingground/andyrecert.sh"
  - "tools/morning.sh"
  - "tools/morning_test.sh"
exclusive: []
contracts: []
result: "tools/provingground/stallwatch.sh (poll, hooked into andyrecert.sh run_one; exit 75, RUN.txt STALLED + INVALID-STALLED lines); morning.sh banner; offline tests only, not verified live. Hash-neutral."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: seed 6111 ran 5.4 h at one virtual second unnoticed. Done when: a frozen virtual clock for 10 min marks the row INVALID-STALLED (exit 75) and morning.sh shows it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 stallwatch.sh marks a row INVALID-STALLED (exit 75) after 10 min of frozen virtual time
- [x] #2 morning.sh prints stalled rows
<!-- AC:END -->
