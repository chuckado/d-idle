---
id: TASK-1803
title: 'appfresh: the app refreshes its working copy when the BUILD stamp differs'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T12:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 1803000
card: "appfresh"
no_milestone: "follows macrelease line"
branch: agent/appfresh
lane: next
verified: offline
owns:
  - "cmd/didleapp/install.go"
  - "cmd/didleapp/install_test.go"
  - "tools/macapp.sh"
  - "tools/macapp_test.sh"
  - "release/macos/menubar/main.swift"
  - "docs/research/mac-installer-2026-12-04.md"
  - "backlog/tasks/task-1803 - appfresh-refresh-the-working-copy-on-a-different-BUILD.md"
evidence: "go test ./cmd/didleapp (BUILD stamp cases, busy, floor, no downgrade); tools/macapp_test.sh"
result: "Equal VERSION no longer hides a newer didle: macapp.sh writes BUILD, didleapp refreshes on a differing or missing BUILD (floor, running and higher-version rules intact, data/ kept, old copy kept as bundle.prev); menu bar failure text says to reopen the app. Offline only; a new notarization run is needed (launcher, helper, bundle/BUILD change)."
exclusive: []
contracts: []
controls: "free: no new tunable, a packaging stamp"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: an app with the same VERSION but a newer didle left the old working copy in place on the owner's Mac. Done when: the BUILD stamp decides equal-version refreshes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Equal VERSION with a different or missing BUILD refreshes; equal BUILD does not; a higher updater version is not downgraded; data kept; running instance waits
- [x] #2 macapp.sh writes BUILD; rule table in the installer doc
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
