---
id: TASK-74309
title: 'adr38b: refresh ADR 0038 tripwire table'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T14:16:00Z'
updated_date: '2026-12-15T21:17:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 68720000
card: "adr38b"
no_milestone: "docs refresh"
branch: agent/adr38b
lane: next
verified: U
evidence: "merged via queue #3084 (commit 43f8f9a, 2026-12-12); not verified live"
owns:
  - "docs/adr/0038-flutter-second-toolchain.md"
exclusive: []
contracts: []
allow-adr: true
result: "ADR 0038 tripwire rows T1, T2, T4, T8, measured numbers and the Windows/Linux plan link refreshed from merged docs; docs only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the ADR said probe results were pending merge. Done when: rows match the merged docs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tripwire rows and measured numbers updated from merged probe docs
<!-- AC:END -->
