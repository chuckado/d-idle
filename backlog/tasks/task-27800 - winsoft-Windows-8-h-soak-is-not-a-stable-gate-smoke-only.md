---
id: TASK-27800
title: 'winsoft: Windows 8 h soak is not a stable gate, the smoke is'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-10T15:30:00Z'
updated_date: '2026-12-10T15:30:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 27800000
card: "winsoft"
no_milestone: "release candidate"
branch: agent/winsoft
lane: next
verified: U
evidence: "merged via queue #2664 (commit d72e6db, 2026-12-10); not verified live"
owns:
  - "release/gates.json"
  - "docs/process/didle-promote-rc-to-stable.md"
  - "docs/process/soak-gates.md"
  - "docs/contracts/soak-gates.md"
  - "tools/didle-gate-check_test.sh"
exclusive: []
result: "Gate G4 now needs only a Windows smoke evidence file (windows-smoke-{soaked}-*.md); docs and the soak-gates contract say the Windows 8 h soak is not a hard gate (owner 2026-12-10). Offline only, not run live."
contracts:
  - "soak-gates"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-10, Windows soak, not a hard gate. Done when: gates.json, the promote doc, soak docs and the gate test agree.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 G4 in release/gates.json requires only the Windows smoke evidence and the docs and contract say the 8 h Windows soak is not a gate
<!-- AC:END -->
