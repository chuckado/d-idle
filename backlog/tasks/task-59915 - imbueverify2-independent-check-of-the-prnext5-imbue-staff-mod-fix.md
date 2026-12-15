---
id: TASK-59915
title: 'imbueverify2: independent check of the prnext5 imbue staff-mod fix'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T16:07:00Z'
updated_date: '2026-12-15T21:00:00Z'
labels:
  - d2d
  - research
milestone: m-18
dependencies: []
priority: medium
ordinal: 59504000
card: "imbueverify2"
branch: agent/imbueverify2
lane: next
verified: U
evidence: "merged via queue #2931 (commit e91375f, 2026-12-11); not verified live"
result: "PASS WITH CHANGES (docs/probes/imbue-verification-2026-12-11.md): fix arithmetic matches game.exe (V read); rebuilt parent 240 of 300 game lines differ, fix 0 (V run); both mutants pass test_drops (test does not pin the fix), commit 1 fails ctest alone, pr_guard 3 FAIL, commit bodies over 3 lines; 10 changes. Fresh oracle rerun not run (owner game on the worker host); not verified live."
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
- [x] #1 oracle entry and state read, disassembly of the 0x20 path, fresh rebuild differential parent vs fix, two mutants, upstream base and rules check; verdict written
<!-- AC:END -->
