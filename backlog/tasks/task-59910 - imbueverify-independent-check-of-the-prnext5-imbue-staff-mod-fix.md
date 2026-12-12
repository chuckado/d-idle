---
id: TASK-59910
title: 'imbueverify: independent check of the prnext5 imbue staff-mod fix'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T15:48:00Z'
labels:
  - d2d
  - research
milestone: m-18
dependencies: []
priority: medium
ordinal: 59503000
card: "imbueverify"
branch: agent/imbueverify
lane: next
verified: U
owns:
  - "docs/probes/imbue-verification-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: prnext5 PR candidate needs an independent verifier before the owner is asked. Done when: docs/probes/imbue-verification-2026-12-11.md carries PASS / PASS WITH CHANGES / FAIL and a numbered change list.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 fresh rebuild differential, disassembly read, mutants and upstream-base check run; verdict written
<!-- AC:END -->
