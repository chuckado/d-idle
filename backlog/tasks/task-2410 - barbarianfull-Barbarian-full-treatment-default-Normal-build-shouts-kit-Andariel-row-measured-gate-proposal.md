---
id: TASK-2410
title: 'barbarianfull: Barbarian build, shouts, kit, Andariel row, gate proposal'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-06T04:22:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: high
ordinal: 735000
card: "barbarianfull"
no_milestone: "owner decision 2026-12-05: the Barbarian is the next class"
branch: agent/barbarian
lane: next
verified: U
partial: true
partial_reason: "A/A, hp2 belt arm and a passing level were not reached; the lab was full and the Windows PC watchdog killed jobs"
owns:
  - "data/gearTiers/barbarian.json"
  - "internal/scenario/geartier_barbarian_test.go"
  - "internal/boss/encounters.json"
  - "internal/boss/encclass_test.go"
  - "data/seeds/heldout.d/barbarian.json"
  - "docs/probes/barbarian-andariel-2026-12-05.md"
  - "docs/classes/barbarian.md"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/barbarian_shouts_test.go"
  - "internal/combat/barbshouts_test.go"
evidence: "offline unit tests (gear tier, encounter row, shout rows); arena cells in docs/probes/barbarian-andariel-2026-12-05.md"
result: "Offline (V unit tests): Barbarian gear tiers T10 to T30 (data/gearTiers/barbarian.json), Andariel class row (off by default), Battle Orders and Shout vital with a 30 s skill-row recast margin on every Barbarian profile, two-class tests. Arena (V, Mac lab, runner-judged, writes after start 0, CHEATED kit, 8 seeds registered first): default table kills 0/6 at clvl 14, 0/7 at 16, 2/8 at 18, 0/8 at 20, 0/8 at 22, 1/7 at 24; frenzy guide 1/8 and war cry table 0/8 at 18; belt hp1x4 1/8. Default build unchanged (no arm separated). Failure is surviving the lair crowd (chicken 3 to 6 per run), not deaths. No A/A, no hp2 arm, no clvl 26. Gate row proposed only (provisional 26), actgates.json untouched. Not verified on the live game."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner picked the Barbarian as the next class (2026-12-05). Done when: a default Normal build is chosen by arena comparison, shouts are profile rows, the Barbarian has a kit tier and an Andariel row, and Andariel from town is measured at clvl 14 to 22 with 8 registered seeds per cell; a gate row is proposed (not written).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Barbarian gear tiers (data) and Andariel encounter row with tests
- [x] #2 Shouts and buffs as profile rows with recast margins, inert without the skill, two-class test
- [x] #3 Seeds registered before any run; build comparison and cells at clvl 14, 16, 18, 20 measured (A/A not run)
- [x] #4 Barbarian gate row proposed in the probe doc
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
