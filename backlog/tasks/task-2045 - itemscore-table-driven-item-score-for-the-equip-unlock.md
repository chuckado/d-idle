---
id: TASK-2045
title: 'itemscore: table driven item score for the equip unlock'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 802045
card: "itemscore"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/gearscore
lane: next
verified: offline
result: "Done by the same package as TASK-1904 (internal/gearscore, one scorer instead of two): resists past the cap add nothing, a 4 column belt beats a 3 column belt (beltColumn weight), merc weight set (role merc), two builds in tests. Weights are our own starting points, U, paraphrased ideas only from the Koolo and SoloLeveling reads. Inert, not wired to the equip unlock."
evidence: "internal/gearscore/score_test.go; go test ./internal/gearscore (offline, no live run)"
controls: "offline unit tests only; weights are U tuning guesses; nothing wired"
owns:
  - "internal/gearscore/score.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the equip unlock needs a scorer. Three recipes exist (prior art doc 3.5): Koolo weights with resists counted only to the 75 cap after the difficulty penalty and belt slots first, jcageman distance from the cap and weapon damage per second, Kolbot decade tiers. Done when: a pure function scores an item for a slot, with weights as data per class and build, a merc weight set, and tests with two builds. Weights are D2R starting points tagged U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Pure scorer and weights file, tags V/S/U
- [x] #2 Tests: resists past cap add nothing; a 16 slot belt beats a 12 slot belt
- [x] #3 Two builds give the order the data says
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
