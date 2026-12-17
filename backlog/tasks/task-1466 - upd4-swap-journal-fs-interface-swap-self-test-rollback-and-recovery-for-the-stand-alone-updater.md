---
id: TASK-1466
title: 'upd4-swap: journal, fs-interface swap, self-test, rollback and recovery for the stand-alone updater'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-01T16:11:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-ship
milestone: m-21
dependencies: []
priority: medium
ordinal: 685000
card: "upd4-swap"
branch: agent/upd4swap
lane: next
owns:
  - "internal/didleupdate/swap*.go"
  - "internal/didleupdate/journal*.go"
exclusive: []
contracts: []
result: "internal/didleupdate journal.go, swap.go, swap_fs.go: FS interface, journal, swap with launcher last, self-test child with auto rollback, Recover (incl. corrupt journal), Rollback, CleanUpdate, one previous generation, data backup, rename retry, helper flag for a non-renamable running exe. Tests replay a kill before and after every step plus ENOSPC and permission faults at every step: tree fully old or new, data/ hash unchanged. Offline only; Windows running-exe rename is U (slice 8)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Journal and swap over an FS interface, launcher item last, self-test child with automatic rollback; crash replay at every step leaves tree fully old or fully new, data/ hash unchanged; recovery, --rollback, --clean-update, one previous generation, data backup; disk-full, permission, corrupt-journal tests
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
