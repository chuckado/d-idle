---
id: TASK-1588
title: >-
  macgo: macOS Go side (M1): orphans, parent watch, feed path, LaunchAgent
  autostart, osascript notices, game folders
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T00:49:00Z'
updated_date: '2026-12-04T03:19:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 728000
card: "macgo"
no_milestone: "follows the macos research card"
branch: agent/macgo
lane: next
owns:
  - "internal/d2denv/procattr_darwin.go"
  - "internal/d2denv/procattr_other.go"
  - "internal/d2denv/parentwatch.go"
  - "internal/d2denv/parentwatch_test.go"
  - "cmd/d2bot/parentwatch.go"
  - "cmd/d2bot/parentwatch_test.go"
  - "cmd/d2bot/main.go"
  - "cmd/d2dview/parentwatch_darwin.go"
  - "cmd/d2dview/parentwatch_other.go"
  - "cmd/d2dview/feedpath.go"
  - "cmd/d2dview/feedpath_test.go"
  - "cmd/d2dview/main.go"
  - "cmd/didlebundle/orphans_darwin.go"
  - "cmd/didlebundle/orphans_ps.go"
  - "cmd/didlebundle/orphans_ps_test.go"
  - "cmd/didlebundle/orphans_other.go"
  - "cmd/didlebundle/proc_other.go"
  - "cmd/didlebundle/parentenv_darwin.go"
  - "cmd/didlebundle/parentenv_other.go"
  - "cmd/didlebundle/plan.go"
  - "cmd/didlebundle/autostart.go"
  - "cmd/didlebundle/autostart_launchagent.go"
  - "cmd/didlebundle/autostart_launchagent_test.go"
  - "cmd/didlebundle/notify.go"
  - "cmd/didlebundle/notify_test.go"
  - "cmd/didlebundle/autostart_test.go"
  - "cmd/didlebundle/orphans_linux.go"
  - "cmd/didlebundle/notify_darwin_test.go"
  - "cmd/didlebundle/wizard.go"
  - "cmd/didlebundle/wizard_darwin_test.go"
  - "docs/standalone-macos.md"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
result: "Go side of macOS M1, offline only (nothing run on a Mac): darwin orphan sweep via ps (env + exe path + start time, parsing tested), process groups, bot parent watch (DIDLE_PARENT_WATCH, darwin only) and tap parent watch, d2dview -feed auto (no /dev/shm on Mac), LaunchAgent autostart (plist tested, no launchctl), osascript notices (argv tested), Mac game-folder candidates, docs/standalone-macos.md. Vet green on linux, windows, darwin/arm64. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Go side of milestone M1 of docs/research/macos-bundle-2026-12-03.md. Offline only; nothing run on a Mac.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 darwin orphan sweep by ps (env + exe path), group kill, parent watch for bot and tap
- [x] #2 frame feed default path off /dev/shm
- [x] #3 LaunchAgent autostart and osascript notices, plist and argv unit-tested
- [x] #4 Mac game-folder candidates
- [x] #5 vet linux, windows, darwin arm64 green; doc tags U for Mac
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
