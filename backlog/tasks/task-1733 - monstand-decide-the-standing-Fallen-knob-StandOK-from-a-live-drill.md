---
id: TASK-1733
title: 'monstand: decide the standing-Fallen knob StandOK from a live drill'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-04T19:40:00Z'
updated_date: '2026-12-17T03:55:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 738000
card: "monstand"
branch: agent/monstand
no_milestone: "from monfid1 bot findings"
lane: next
owns:
  - "internal/env/tuning_combat.go"
  - "internal/combat/threat.go"
  - "internal/combat/evidence_test.go"
  - "internal/combat/classdata/standers.json"
  - "data/darklaunch/combat.standOK.json"
exclusive: []
contracts: []
result: "merged, not verified live. The stander list moved from a Go map to classdata/standers.json (AI name; data.Monster has no aip column); StandOK stays 0, marked [dark-launch], row extended to 2026-12-19. Live drill for the lab lane: a Fallen standing at distance with StandOK=1; signal: standOK kept evidence line and the bot walks up to it, writes after start 0. Extra files (coordinator note: bot lane): internal/combat/threat.go, evidence_test.go, classdata/standers.json."
evidence: "go test -p 1 ./internal/combat ./internal/env green; TestStandersAreData (class-independent: monster AI keyed)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
StandOK is 0 (tuning_combat.go:76,116): a standing Fallen is dropped as never in range, while game.exe's Fallen stands until aip2=10 or until hit or rallied. Drill it and set the default. Source: docs/research/act1-monster-fidelity-2026-12-04.md section 8. Build flexibility: the fix is data (a row or field in the monster table or combat profile), never a monster name or class check in Go; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The rule is implemented from data and a unit test covers it for two builds
- [x] #2 The card result says what is verified live and what is not
<!-- AC:END -->
