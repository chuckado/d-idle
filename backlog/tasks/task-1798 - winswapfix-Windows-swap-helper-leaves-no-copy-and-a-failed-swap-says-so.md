---
id: TASK-1798
title: 'winswapfix: Windows swap helper leaves no copy and a failed swap says so'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-05T13:43:00Z'
labels:
  - bot
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 755000
card: "winswapfix"
no_milestone: "follows wincheck findings 1 and 2"
branch: agent/winswapfix
lane: next
verify: live
verified: live
controls: "claim: after a Windows swap no didle-swap copy stays in the temp folder and a failed swap leaves a record the next start prints; event: each e2e test; hero: stand-in file, no game; gear: free: none; seeds: free: no game outcome measured; code: launchers built from this branch (0.1.0 and 0.2.0); clock: free: wall time only; judge: asserts in e2e_windows_test.go; can fail: yes, the wincheck run before the fix left five copies and no record; decision rule: stale-copy sweep at start is unit-tested only (U live)"
evidence: "TestWinRealSwapChain, TestWinRealSwapWithLockedFolder, TestWinRefusals pass as .exe on the Windows PC with TEMP set to a private folder; cmd/didlebundle swapresult_test.go passes on Linux and Windows"
result: "The helper swaps, then a hidden cmd deletes its temp copy after a ping delay; copies older than 10 minutes whose launcher pid is gone (or older than a day) are swept at the next launcher start and by the helper. A failed helper swap writes .upd/last-swap.json (op, step, error, what was kept, time); the next start, --update/--rollback and status print reason, what was kept and didle --clean-update to stderr (stdout stays clean for --json); a good swap clears it. Verified live on the Windows PC: no copy left after update, rollback and a held-file failure; the failure record and message appear. Not verified live: the start-time sweep (unit tests with a fake pid check only), the dashboard notice (not done)."
owns:
  - "cmd/didlebundle/swapresult.go"
  - "cmd/didlebundle/swapresult_test.go"
  - "cmd/didlebundle/selfdelete_windows.go"
  - "cmd/didlebundle/selfdelete_other.go"
  - "cmd/didlebundle/update.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/e2e_windows_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: wincheck findings 1 and 2: the Windows swap helper copy in the temp folder was never deleted and a failed helper swap was silent. Done when: the copy goes after the swap (cmd ping-delay del, stale ones swept at the next start by age and dead pid), and a failed swap leaves .upd/last-swap.json that the next start and status print with reason, what was kept and didle --clean-update.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 helper temp copy deleted after the swap and stale copies at the next start
- [x] #2 failed helper swap writes .upd/last-swap.json; next start and status print it
- [x] #3 native Windows e2e: no helper copy, failure record and message
<!-- AC:END -->
