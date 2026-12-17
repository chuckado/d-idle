---
id: TASK-74305
title: 'relreviewer: correct the false app-release required reviewer claim'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T06:16:00Z'
updated_date: '2026-12-15T21:16:00Z'
labels:
  - docs
  - chore
  - lane-ship
dependencies: []
priority: medium
ordinal: 68719000
card: "relreviewer"
no_milestone: "docs correction"
branch: agent/relreviewer
lane: next
verified: U
evidence: "merged via queue #3079 (commit 6f32c67, 2026-12-12); not verified live"
owns:
  - ".github/workflows/didle-release.yml"
  - ".github/workflows/app-release.yml"
  - "docs/self-update-didle.md"
  - "docs/self-update-release.md"
  - "docs/design/standalone-selfupdate-2026-12-01.md"
  - "docs/research/self-update-design.md"
  - "docs/live-checks.md"
exclusive: []
contracts: []
result: "Docs and workflow comments corrected: app-release has no required reviewer (V, gh api 2026-12-12); comments and docs only, YAML parses identically; not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Docs and workflow comments state no required reviewer exists today, the existing controls, and the owner TODO; workflow YAML parses identically
<!-- AC:END -->
