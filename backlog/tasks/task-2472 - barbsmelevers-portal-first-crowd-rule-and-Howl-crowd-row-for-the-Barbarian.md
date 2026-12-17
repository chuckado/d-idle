---
id: TASK-2472
title: 'barbsmelevers: portal-first crowd rule and Howl crowd row for the Barbarian (levers 1 to 3 of the SME review)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-06T13:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 2452000
card: "barbsmelevers"
no_milestone: "follows barbsme review"
branch: agent/barbsme
lane: next
verified: U
partial: true
partial_reason: "lab measurement partial: 6 to 8 of 16 seeds, no kills in any arm; rerun on an idle PC and add portal-scroll supply; see the probe note"
result: "Profile `safety` block (crowdN 4, crowdPortalPct 45 for the four Barbarian profiles; class-agnostic mechanism in internal/combat/safetyrule.go, reuses the crowd rule and town portal decision) and mark-row gates minNear/maxLifePct with a Howl self row (4 within 6, life 85 or less). Ships ON, no knob, no dark-launch row. Lever 3: Akara stocks Minor only in every difficulty (V, Misc.txt AkaraMin/Max read this run). Measured on the Windows lab, PARTIAL (6 to 8 of 16 seeds, jobs stopped by the owner-activity watchdog): levers 0 kills 0 deaths, A/A 0 kills 0 deaths twice; levers not worse than the A/A spread (lowest life 39 vs 30/32, hits and potions higher but within A/A noise), not better (chickens 14 vs 15/19, town-portal 1; the Barbarian often has no portal scroll). Howl fires. Details in the probe note; writes after start 0."
owns:
  - "internal/combat/safetyrule.go"
  - "internal/combat/safetyrule_test.go"
  - "internal/combat/classdata.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/fighter.go"
  - "internal/combat/mark.go"
  - "internal/combat/slot_test.go"
  - "data/seeds/heldout.d/barbarian.json"
  - "internal/town/shop.go"
  - "internal/town/town_test.go"
  - "internal/env/tuning_town.go"
  - "docs/knobs.md"
  - "docs/probes/barbarian-levers-2026-12-06.md"
exclusive: []
contracts: []
updated_date: '2026-12-07 21:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SME review levers 1 to 3 (docs/probes/barbarian-sme-review-2026-12-06.md): the Normal Barbarian chickens 19 of 23 times on Catacombs 4 with no portal tried and has no crowd control. Done when: the rules are profile data, tested on two classes, and measured against an A/A on paired seeds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Portal-first crowd numbers as a class-agnostic profile rule, tests on two classes
- [x] #2 Howl crowd side action (4 within 6, life 85 or less) as mark-row data
- [ ] #3 Paired 16-seed measurement with A/A first, or the reason it was not run, in the probe note
- [x] #4 Akara stock claim checked with evidence
<!-- AC:END -->
