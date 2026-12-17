---
id: TASK-74449
title: >-
  earned-rogue2: the free Rogue claim fires on the first town trip and a bounded
  errand
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T04:23:00Z'
updated_date: '2026-12-15T22:34:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 68759000
card: "earned-rogue2"
branch: agent/earned-rogue2
lane: next
verified: U
evidence: "merged via queue #3256 (commit eeb2545, 2026-12-14); not verified live"
owns:
  - "internal/bot/mercclaim.go"
  - "internal/bot/mercclaim_test.go"
  - "internal/bot/rogueerrand_test.go"
  - "internal/bot/playeraction.go"
  - "internal/bot/resource.go"
  - "internal/bot/runner.go"
  - "internal/env/tuning_merc.go"
exclusive: []
contracts: []
result: "Gap proved with the fake env: a town trip for chores walks the hero out in one action so claimStep never saw the visit (rogueClaimStep ran only from runGoal, outside a trip), and a field hero never went home for it. Fix: the claim runs inside the trip (mercChore) in the Encampment, plus a bounded errand (merc.claimErrandClvl 20, merc.claimErrandWaitMin 15, 30 min gap). Act 2+ heroes are not covered (ClaimNeeded is Act 1 only). Offline unit tests, Sorceress and Paladin; not verified live. Build-specific: none."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A trip for chores claims the free Rogue in the Encampment
- [x] #2 A bounded errand (merc.claimErrandClvl, merc.claimErrandWaitMin) takes an untended Act 1 hero home once
- [x] #3 Tests for Sorceress and Paladin
<!-- AC:END -->
