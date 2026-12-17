---
id: TASK-1804
title: 'openwait: open the dashboard only after the server answers'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-05T14:35:00Z'
labels:
  - ops
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 757000
card: "openwait"
no_milestone: "bug fix on the macrelease line"
branch: agent/openwait
lane: next
verify: live
verified: U
owns:
  - "cmd/didlebundle/openwait.go"
  - "cmd/didlebundle/openwait_test.go"
  - "cmd/didlebundle/background.go"
  - "cmd/didlebundle/background_test.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/monitor.go"
  - "cmd/didlebundle/orphans_test.go"
  - "cmd/didlebundle/run_test.go"
  - "cmd/didlebundle/tray_model.go"
  - "docs/probes/open-wait-2026-12-05.md"
  - "docs/standalone-bundle.md"
evidence: "go test -p 1 ./cmd/didlebundle ok; Linux timing run with the real binary: old opens 6 s before the first answer, new 3 ms after (docs/probes/open-wait-2026-12-05.md)"
result: "Every dashboard open path waits (bounded 90 s) for the first HTTP answer: openwait.go used by announce and cmdOpen; tray row off while starting; unit tests with a late server. Verified on Linux with the real binary, NOT on the Mac or Windows. The launcher didle changes, so a new bundle and app build is needed; main.swift is unchanged."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner saw a page that did not load until refreshed. Done when: every open path waits for the first HTTP answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didle open, --open and the tray open the page only after the dashboard answers HTTP (bounded 90 s)
- [x] #2 unit tests with a late server fail before the fix
- [ ] #3 timing checked live on the Mac
<!-- AC:END -->
