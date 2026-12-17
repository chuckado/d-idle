---
id: TASK-74386
title: 'uigo2: the launcher publishes the viewer address as ui-addr beside ui-token'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T19:27:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 68741000
card: "uigo2"
no_milestone: "follow-up of uigo: Finder launch needs the address"
branch: agent/uigo2
lane: next
verified: offline
evidence: "merged via queue #3189 (commit c6abfcc, 2026-12-13). publishUIAddr and its clean-exit removal: cmd/didlebundle/uiaddr.go:51-62; go test -p 1 -count=1 -run TestPublishUIAddr ./cmd/didlebundle passes (uiaddr_test.go:11, per OS path). Not run with the real app."
owns:
  - "cmd/didlebundle/uiaddr.go"
  - "cmd/didlebundle/uiaddr_test.go"
  - "cmd/didlebundle/main.go"
  - "docs/ui-go-side.md"
exclusive: []
result: "Launcher writes and removes ui-addr beside ui-token; unit-tested per OS path, not run with the real app"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a Finder-launched window has no address (ports are random per run); the app reads ui-addr. Done when: the launcher publishes and removes it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Launcher writes one line http://127.0.0.1:PORT to ui-addr beside ui-token (0600, temp then rename) and removes it on clean exit
- [x] #2 Tests per OS path
<!-- AC:END -->
