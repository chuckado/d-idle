---
id: TASK-13600
title: >-
  dlretire1207: retire bot.corpseSpiralRun, combat.antidoteNormal,
  merc.earlyHireLevel
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T21:00:00Z'
updated_date: '2026-12-07T23:11:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 736000
card: "dlretire1207"
no_milestone: "ledger hygiene, owner decision 2026-12-07"
branch: agent/dlretire1207
lane: next
verified: U
owns:
  - "data/darklaunch/bot.corpseSpiralRun.json"
  - "data/darklaunch/combat.antidoteNormal.json"
  - "data/darklaunch/merc.earlyHireLevel.json"
  - "internal/env"
  - "internal/bot"
  - "internal/combat/hard.go"
  - "internal/resource"
  - "internal/merc"
  - "docs/knobs.md"
evidence: "go vet and go test -p 1 per package on the worker host; tools/preflight-local.sh"
result: "R for all three, no behaviour change (no evidence to graduate): knobs removed with today's OFF behaviour, dead paths deleted (gear-first corpse run past the area ban, AntidoteNeededOn, earlyHireLevel), rows status retired, keys registered in internal/env/retired_*.go. Tests on Paladin and Sorceress. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-07: retire the three rows expiring 12-08/09. Done when: knobs gone, rows retired, behaviour unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Three rows retired, knobs removed, behaviour unchanged
- [x] #2 Tests on Paladin and Sorceress
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
