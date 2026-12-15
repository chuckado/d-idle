---
id: TASK-27531
title: >-
  labdriver2: migrate the earned-run driver (phase2b, wave scripts) to
  tools/labdriver
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T14:22:00Z'
updated_date: '2026-12-15T20:41:00Z'
labels:
  - ops
  - feature
milestone: m-23
dependencies: []
priority: medium
ordinal: 27331000
card: "labdriver2"
branch: agent/labdriver2
lane: next
verified: U
evidence: "merged via queue #2656 (commit fde9398, 2026-12-10); not verified live"
result: "gap table, TTL-by-host classification, refused-start backoff, queue reload, ledger, cwd/env/m4_pre, migrate ttl_kills/giveup in tools/labdriver (42 fake-host tests pass) and docs/process/labdriver-migration.md (switch at a batch boundary, rollback); not run on a live host, no live queue touched"
owns:
  - "tools/labdriver"
  - "docs/process/labdriver-migration.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Gap table phase2b/wave scripts vs labdriver in docs/process/labdriver-migration.md
- [x] #2 Missing pieces implemented in tools/labdriver with fake-host tests
- [x] #3 Runbook says when to switch (batch boundary) and how to roll back
<!-- AC:END -->
