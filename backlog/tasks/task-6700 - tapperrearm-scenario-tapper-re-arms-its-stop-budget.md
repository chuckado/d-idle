---
id: TASK-6700
title: 'tapperrearm: scenario tapper re-arms its stop budget'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T12:10:00Z'
updated_date: '2026-12-07T12:10:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-lab
dependencies: []
priority: medium
ordinal: 735000
card: "tapperrearm"
no_milestone: "harness fix for the scenario campaign"
branch: agent/tapperrearm
lane: next
verified: U
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
evidence: "go vet and go test -p 1 ./cmd/d2scenario ./internal/scenario ok on the worker host at nice 19; TestTapperRearmsASpentStopBudget (Paladin and Sorceress shapes)"
result: "Campaign tapper (cmd/d2scenario/tap.go) re-arms a chunk's spent stop budget (8 stops) on a hero level-up (GET /api/hero) or after 3600 virtual s, logs each re-arm in taps.log with the reason, hard cap 40 stops per chunk. Harness only, offline tests, NOT verified live. Not done: worn-gear trigger (no reachable signal in the tapper), the in-bot TapEngine has no stop budget (it relies on the board's cooling), so internal/scenario is unchanged."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: arm A seed 2602 (job 20261207-025828-37a37b-47b8c1) used all 8 Stop taps, then skipped Andariel for the rest of the run while the hero outlevelled her. Done when: the budget re-arms on a level-up or a long wait, capped, logged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 spent budget re-arms on a level-up or 60 virtual minutes, each re-arm logged with its reason
- [x] #2 hard cap of 40 stops per chunk; no re-arm without a trigger; tests for all three
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
