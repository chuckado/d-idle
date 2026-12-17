---
id: TASK-53600
title: 'bosscapneeds: needs-you row when the bot gives up on an optional quest'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T01:42:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 50301000
card: "bosscapneeds"
no_milestone: "held 0.1.9 fix"
branch: agent/land019-p2
lane: next
ship: on
result: "Gave-up cap now raises Needs-you row quest:gaveup:<id> (Try again = the existing retry route, which lifts the cap); cleared on lift or quest done. Offline only (not verified live). TestGaveUpNeedsRowAndTryAgain fails on old code (no row), Paladin and Sorceress. No knob: app config hash unchanged."
evidence: "log line: quest board: gave up spending gold on <quest>"
verified: U
owns:
  - "internal/questboard/"
  - "internal/bot/"
  - "internal/merc/"
  - "internal/env/tuning_quests.go"
  - "cmd/d2bot/mercwire.go"
  - "cmd/d2bot/questwire.go"
  - "docs/knobs.md"
  - "backlog/tasks/task-50901*"
  - "docs/questboard.md"
exclusive: []
contracts: []
knob: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Needs-you row quest:gaveup:<id> with Try again (existing retry route), Paladin and Sorceress
- [x] #2 docs/questboard.md spend cap section updated
<!-- AC:END -->
