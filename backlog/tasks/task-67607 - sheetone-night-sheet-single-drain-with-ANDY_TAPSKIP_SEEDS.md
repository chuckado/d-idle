---
id: TASK-67607
title: 'sheetone: night sheet single drain with ANDY_TAPSKIP_SEEDS'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T22:46:00Z'
updated_date: '2026-12-15T21:09:00Z'
labels:
  - docs
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 67602000
card: "sheetone"
branch: agent/sheetone
lane: next
verified: U
evidence: "merged via queue #3000 (commit 0386a49, 2026-12-11); not verified live"
result: "Night sheet and dry-run note use the single drain ANDY_TAPSKIP_SEEDS=6112:0 ANDY_SLOTS=3 (checked against merged andyrecert.sh, bash -n ok); two-drain plan kept as fallback; not run live."
owns:
  - "docs/process/night-final-sheet-2026-12-11.md"
  - "docs/process/night-dry-runs-note-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: tapseeds (#2996) makes the second drain unnecessary. Done when: both docs show the single drain.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sheet and dry-run note use the single drain
<!-- AC:END -->
