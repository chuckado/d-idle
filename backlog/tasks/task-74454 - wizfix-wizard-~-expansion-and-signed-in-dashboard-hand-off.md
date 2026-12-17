---
id: TASK-74454
title: 'wizfix: wizard ~ expansion and signed-in dashboard hand-off'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T16:08:00Z'
updated_date: '2026-12-15T22:35:00Z'
labels:
  - bot
  - bug
  - lane-ship
milestone: m-19
dependencies: []
priority: medium
ordinal: 68762000
card: "wizfix"
branch: agent/wizfix
lane: next
verified: U
evidence: "merged via queue #3260 (commit 7570e4f, 2026-12-14); not verified live"
owns:
  - "cmd/didlebundle/wizard.go"
  - "cmd/didlebundle/webwizard.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/wizard_test.go"
  - "cmd/didlebundle/webwizard_test.go"
exclusive: []
contracts: []
result: "Both fixed and unit-tested offline (go test ./cmd/didlebundle/ -p 1); not verified live. ~ expands in web and terminal wizard (error names typed text); the setup page gets the dashboard link with ?t=TOKEN from the token file via /api/state only once d2bot wrote it, token never logged."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A leading ~ or ~/ in the game path is expanded (web and terminal), error names what was typed
- [x] #2 The wizard page moves to the dashboard link carrying the token, never logged
<!-- AC:END -->
