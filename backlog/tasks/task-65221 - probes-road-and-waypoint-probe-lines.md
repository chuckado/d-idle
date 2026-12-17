---
id: TASK-65221
title: 'probes: road and waypoint probe lines'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T21:13:00Z'
labels:
  - bot
  - probe
  - lane-bot
dependencies: []
priority: medium
ordinal: 64605000
card: "probes"
no_milestone: "one-off probe for tonight's recert"
branch: agent/probes
lane: next
result: "Logging only, unit-tested (bot package green), not live. New lines: waypoint: touch skipped, waypoint: active, road: entry, road: chicken, road: death; each once per key per game; no decision reads them."
verified: U
controls: TODO
owns:
  - "internal/bot/roadprobe.go"
  - "internal/bot/roadprobe_test.go"
  - "internal/bot/waypoints.go"
  - "internal/bot/loop.go"
  - "internal/bot/observe.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/runner.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Step 0 of barracks-and-waypoints design. Hash-neutral.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Probe lines for waypoint skip/active, road entry, road chicken/death; logging only
- [x] #2 Runtime-checked tests: lines appear once, no decision change
<!-- AC:END -->
