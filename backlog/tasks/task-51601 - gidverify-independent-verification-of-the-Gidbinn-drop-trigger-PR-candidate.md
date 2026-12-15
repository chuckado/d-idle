---
id: TASK-51601
title: 'gidverify: independent verification of the Gidbinn drop trigger PR candidate'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T01:57:00Z'
updated_date: '2026-12-11T02:04:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 50302000
card: "gidverify"
no_milestone: "verification of an upstream PR candidate"
branch: agent/gidverify
result: "FAIL: game.exe binds record 0x11 only to class-407 units (FUN_005b1cf0, V run), so the PR's 5/36 deviations are fixture artifacts; the patch also allows a second Gidbinn drop (V run). Offline (emulator and d2d unit tests), not verified live."
lane: next
verified: U
evidence: "merged via queue #2828 (commit f8cac5d, 2026-12-11); not verified live"
owns:
  - "docs/probes/gidbinn-pr-verification-2026-12-10.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier for gidpr (task-50800): PASS / PASS WITH CHANGES / FAIL. Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 oracle re-run from FUN_00543a30 and compared with decomp78-kill.txt
- [x] #2 record 0x11 binding checked (which units run the slot)
- [x] #3 before/after columns rebuilt and run
- [x] #4 verdict written with evidence lines
<!-- AC:END -->
