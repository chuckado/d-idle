---
id: TASK-59504
title: 'radverify2: independent re-verification of the Radament search PR candidate r2'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T14:52:00Z'
updated_date: '2026-12-11T15:04:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 58401000
card: "radverify2"
no_milestone: "docs-only verification"
branch: agent/radverify2
lane: next
verified: U
evidence: "merged via queue #2920 (commit 0c310f5, 2026-12-11); not verified live"
owns:
  - "docs/probes/radament-search-reverification-2026-12-11.md"
exclusive: []
contracts: []
result: "PASS WITH CHANGES (docs/probes/radament-search-reverification-2026-12-11.md): oracle 864 byte-identical, squashed trees 48 then 0 mismatches, other 3 tests ok, every superunique exit sets bit 8, search reads bit 8 only; 5 changes (draft item 1 wrong, unique maker bits incomplete, quest-hook stub unstated, fixup and rebase on new upstream). Offline, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus re-verification of fork 71188c8c5 and docs 360a9363b; verdict doc only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 makers claim re-read in the disassembly
- [x] #2 both sides rebuilt and rerun on the worker host
- [x] #3 bit 8 claim read in the search callback
- [x] #4 draft text checked (facts, leaks, proof standard)
- [x] #5 squash content checked
<!-- AC:END -->
