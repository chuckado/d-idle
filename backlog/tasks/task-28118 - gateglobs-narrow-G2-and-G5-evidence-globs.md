---
id: TASK-28317
title: 'gateglobs: narrow G2 and G5 evidence globs'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-10T15:09:00Z'
labels:
  - docs
  - chore
milestone: m-1
dependencies: []
priority: medium
ordinal: 27911000
card: "gateglobs"
branch: agent/gateglobs
lane: next
verified: U
evidence: "merged via queue #2688 (commit 6f41013, 2026-12-10); not verified live"
owns:
  - "release/gates.json"
  - "tools/didle-gate-check_test.sh"
  - "docs/process/didle-promote-rc-to-stable.md"
exclusive: []
contracts: []
result: "G2 matches only linux-soak-{soaked}-rc-bound-* and -standin-* write-ups, G5 only update-drill-real-*; gate table for didle-v0.1.6 now G5 MISSING (was PARTIAL), G2 PARTIAL; effective config unchanged. Offline only, not live."
updated_date: '2026-12-11 00:30'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 G2 and G5 globs narrowed, test updated, effective config unchanged
<!-- AC:END -->
