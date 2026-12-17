---
id: TASK-21700
title: 'hcarena: hardcore Andariel arena row, trigger.mode hardcore writes the operator field, A/A seeds registered'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T20:00:00Z'
updated_date: '2026-12-08T20:00:00Z'
labels:
  - bot
  - feature
  - unverified-live
  - lane-lab
dependencies: []
priority: medium
ordinal: 735000
card: "hcarena"
no_milestone: "coordinator brief 2026-12-08: first unblocked card of the hardcore chain (design note mode-keyed-variables section 7)"
branch: agent/hcarena
lane: next
verified: U
owns:
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/newkinds_test.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/main_test.go"
  - "tools/provingground/scenarios/loadout-atk.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "data/seeds/heldout.d/hcarena.json"
exclusive: []
contracts: []
evidence: "go vet and go test of internal/scenario, cmd/d2scenario, internal/bot; d2scenario setup-golden -write; data/seeds/check.py"
result: "Scenario field trigger.mode (softcore|hardcore); hardcore makes d2scenario write config.json hardcore true (the operator field, so the overlay loads and a game-bit mismatch is a start error); row arena.andariel.sorceress-atk.l18-t10-merc-hc (Sorceress, seeds 2900-2907, expect_label Unverified, CHEATED setup), tiers and setup golden rows, seeds 2900-2915 registered (A and A/A arms). NOT verified: no lab run, no hardcore character was created; the OOG hardcore create and the flag read back are lab steps. No hardcore value of ours (all rows stay S/UNVERIFIED)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the hardcore overlay (data/modevars/hardcore.json) has 12 UNVERIFIED rows and no cell that runs a boss arena with it on. Done when: a registered arena row runs with the hardcore mode set the supported way (operator field), seeds and tiers are in place, offline tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trigger.mode accepts softcore or hardcore (unknown refused by name), reaches Setup and config.json for two classes
- [x] #2 hardcore arena row with tiers row, setup golden and registered seeds 2900-2915
- [ ] #3 Live: hardcore character created through the OOG flow, flag read back, A/A cell run in the night window (lab step, not done here)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
