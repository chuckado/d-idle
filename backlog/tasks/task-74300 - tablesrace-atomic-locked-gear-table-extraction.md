---
id: TASK-74300
title: 'tablesrace: atomic, locked gear table extraction'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T05:06:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 68717000
card: "tablesrace"
branch: agent/tablesrace
lane: next
verified: U
evidence: "merged via queue #3082 (commit bbaac2a, 2026-12-12); not verified live"
owns:
  - "internal/gear/tables.go"
  - "internal/gear/lock_unix.go"
  - "internal/gear/lock_other.go"
  - "internal/gear/tables_race_test.go"
exclusive: []
contracts: []
result: "Temp+rename writes and an advisory extract.lock with a recheck under it; race tests pass on the worker host; reader test fails on the old code; not verified live."
updated_date: '2026-12-13 17:44'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 writeTables renames temp files into place; concurrent extractors serialised by a lock with a recheck
- [x] #2 race tests pass and the reader test fails on the old code
<!-- AC:END -->
