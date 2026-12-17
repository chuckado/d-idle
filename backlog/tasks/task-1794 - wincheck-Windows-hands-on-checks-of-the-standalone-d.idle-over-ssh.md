---
id: TASK-1794
title: 'wincheck: Windows hands-on checks of the standalone d.idle over ssh'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-05T13:26:00Z'
updated_date: '2026-12-05T13:47:00Z'
labels:
  - docs
  - probe
  - lane-ship
dependencies: []
priority: medium
ordinal: 754000
card: "wincheck"
no_milestone: "probe record"
branch: agent/wincheck
lane: next
verify: live
verified: live
controls: "claim: process, update and stop behaviour of the 0.1.4 Windows bundle over ssh in session 0, label V per row; event: each row; hero: fresh Sorceress, zero writes; gear: free: none; seeds: free: no game outcome measured; code: didle 0.1.4 release asset sha 4a2bf0b5, test launchers built from this branch; clock: free: wall time only; judge: free: hand-read output; can fail: yes, the locked-folder row and the helper copy left behind were found; decision rule: a row not run stays U"
owns:
  - "docs/probes/windows-hands-on-2026-12-05.md"
  - "cmd/didlebundle/e2e_windows_test.go"
evidence: "docs/probes/windows-hands-on-2026-12-05.md; TestWinRealSwapChain, TestWinRefusals, TestWinRealSwapWithLockedFolder pass as .exe on the Windows PC"
result: "Ran on the Windows PC over ssh (session 0): download, sha and signature, version and game check, hidden start with no console window, status and stop saving the hero, second exe, Ctrl+C, kill (all children gone in 4.2 s), tray off/on and DIDLE_NO_TRAY, autostart on and off reverted, notify test, rights of the token, and the native two-launcher update chain (swap through the helper, rollback, 10 refusals, a locked folder). Not seen: the tray icon, toast, browser notices, the window of a real console, autostart after a login (owner list with a 2-minute procedure in the record). Findings: the swap helper copy is never deleted, a failed helper swap is silent, the Windows unit tests fail on Unix fixtures (66)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Windows checks 1-5 run over ssh on the Windows PC and recorded with V/U tags
- [x] #2 Native Windows update chain with real launchers runs: swap, rollback, refusals, locked folder
- [x] #3 What needs the owner's eyes and a 2-minute procedure are listed
<!-- AC:END -->
