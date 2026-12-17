---
id: TASK-44000
title: 'g7faithful: faithful Baal-kill fixture bytes for the G7 synthetic save'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - bot
  - probe
  - merged-not-verified
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 744000
card: "g7faithful"
branch: agent/g7faithful
lane: next
verified: U
owns:
  - "cmd/d2bot/automation_baal_synth_test.go"
  - "docs/probes/baal-unlock-faithful-2026-12-10.md"
evidence: "go test -count=1 -p 1 -run SyntheticBaal ./cmd/d2bot passes with word 0x2001 and progression byte 5 x (d + 1) (decomp76 Q2..Q4, V run values)."
result: "Fixture now writes what game.exe writes (0x2001, progression 5 x (d+1), played-difficulty byte); a test fails on drift. Detection and ledger/gate unlock pass. Still a synthetic save, not a real kill; the Nightmare restart (B1/B2) is not exercised. Not verified live."
controls: "no measurement: offline test fixture only; no game, no writes"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp76 found the G7 synthetic save only partially faithful. Done when the fixture matches the game bytes, a test pins them and a new probe records the honest verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fixture writes 0x2001 and the progression byte 5 x (d + 1) for Sorceress and Paladin
- [x] #2 A test fails when the fixture differs from the game values
- [x] #3 New probe with the GATE G7 line
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
