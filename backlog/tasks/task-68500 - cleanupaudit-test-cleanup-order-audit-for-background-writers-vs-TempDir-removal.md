---
id: TASK-68500
title: 'cleanupaudit: test cleanup-order audit, background writers vs TempDir removal'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T23:00:00Z'
updated_date: '2026-12-15T21:09:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 68500000
card: "cleanupaudit"
no_milestone: "CI flake fix"
branch: agent/cleanupaudit
lane: next
verified: U
evidence: "merged via queue #3002 (commit 528488b, 2026-12-11); not verified live"
owns:
  - "docs/process/cleanup-order-audit-2026-12-11.md"
result: "Docs only: ranked table of tests and rigs whose background writers can outlive their TempDir (same shape as the orderflake bug). Static read plus a grep-level scan; no tests run, nothing reproduced."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Audit *_test.go and helpers for background goroutines writing under a temp dir whose stop/cancel is registered so that the dir removal can run first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ranked table (top 15 plus count of the rest) with file:line, ordering, joined or not, risk, fix
<!-- AC:END -->
