---
id: TASK-25709
title: >-
  didleon: the packaged app plays in d.idle mode (overlay and ladder runewords
  on)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-09T02:02:00Z'
updated_date: '2026-12-09T02:33:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 25606000
card: "didleon"
no_milestone: "user decision 2026-12-08"
branch: agent/didle-app-on
lane: next
ship: on
evidence: "d2d log line 'ladder runewords: on (d.idle mode)' and info overlay=<hash8> in the soak bundle"
verified: U
result: "Packaged app (all OS) now plays in d.idle mode: overlay fragments ship in d2d/overlay (didlepack --overlay, 3 workflows), plan passes --overlay-dir, ladder runewords on via knob items.ladderRunewords (one route) when the overlay is on; vanilla heroes load unchanged. Offline tests only; not verified live (checklist in docs/standalone-bundle.md). Release note: the app now runs in d.idle mode: Marks bank, currency rows and ladder runewords."
owns:
  - "cmd/didlepack"
  - "cmd/didlebundle"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/playertuning_test.go"
  - "cmd/d2bot/d2dloadsave_test.go"
  - "docs/standalone-bundle.md"
  - ".github/workflows/didle-release.yml"
  - ".github/workflows/didle-mac-bundle.yml"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 overlay shipped in d2d/overlay of all three bundles; plan passes --overlay-dir
- [x] #2 ladder runewords on from the knob when the overlay is on; one route
- [x] #3 vanilla hero still loads; docs updated
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
