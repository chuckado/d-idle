---
id: TASK-61801
title: 'macdrain: can the Andariel recert drain run on the Mac host'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T16:19:00Z'
updated_date: '2026-12-15T21:00:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 59504000
card: "macdrain"
no_milestone: "one-off feasibility note"
branch: agent/macdrain
lane: next
verified: U
evidence: "merged via queue #2930 (commit 1a6efb7, 2026-12-11); not verified live"
owns:
  - "docs/process/drain-on-mac-feasibility-2026-12-11.md"
exclusive: []
contracts: []
result: "NO for tonight: andyrecert.sh needs a macOS port, the Mac e882f88b engine is unproven (pin lists a2b3c04428), Mac rows cannot read Earned or count for G1 without a determinism qualification, Mac host load 18.9. Read-only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Feasibility doc written (NO for tonight, blockers listed)
<!-- AC:END -->
