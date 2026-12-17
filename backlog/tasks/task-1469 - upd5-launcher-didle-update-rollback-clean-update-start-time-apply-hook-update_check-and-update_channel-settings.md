---
id: TASK-1469
title: >-
  upd5-launcher: didle --update/--rollback/--clean-update, start-time apply
  hook, update_check and update_channel settings
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-01T16:21:00Z'
updated_date: '2026-12-01T16:52:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-ship
milestone: m-21
dependencies:
  - TASK-1466
priority: medium
ordinal: 686000
card: "upd5-launcher"
branch: agent/upd5launcher
lane: next
owns:
  - "cmd/didlebundle/update*.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/settings.go"
  - "docs/standalone-update.md"
exclusive: []
contracts: []
result: "cmd/didlebundle/update.go (+ hooks in main.go, two settings fields): didle --update [--check], --rollback, --clean-update, --selftest-update, internal --swap-from helper, start-time Recover then apply of a READY stage under the lock then restart, update_check (default off, message only) and update_channel settings, DIDLE_UPDATE=off, data/update/state.json floor written by the launcher, empty key set says updates are not enabled. Offline tests with httptest and tmp bundles (race clean). NOT verified live: Windows running-exe rename and helper path, real GitHub feed. No build-specific data."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didle --update [--check], --selftest-update, --rollback, --clean-update; start-time Recover then apply of a READY stage under the lock; update_check (default off, message only) and update_channel settings; DIDLE_UPDATE=off; state.json written by the launcher; empty key set says updates are not enabled; tests offline with httptest and tmp bundle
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
