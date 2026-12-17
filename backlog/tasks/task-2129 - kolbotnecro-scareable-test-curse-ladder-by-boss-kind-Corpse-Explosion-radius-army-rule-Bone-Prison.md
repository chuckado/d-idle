---
id: TASK-2129
title: 'kolbotnecro: scareable test, curse ladder by boss kind, Corpse Explosion radius, army rule, Bone Prison'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 753000
card: "kolbotnecro"
branch: agent/kolbotnecro
lane: next
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "internal/combat/necro.go"
  - "internal/combat/necro_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Necromancer rules from Attacks/Necromancer.js and SoloPlay NecromancerAttacks.js: Terror, Confuse, Attract only on scareable monsters (Skill.js:474-500), Dim Vision never on Oblivion Knights, Iron Maiden only at Duriel in Normal (126-232), Corpse Explosion radius floor((skill level + 7) / 3) and at most two corpses while the army is not full (478-531), revive filters (561-577), Bone Prison every 2 s at most (260-270), Terror as an escape (283-286). Summon counts are done (curve step3); mage cap 4 is still a U upper bound. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Scareable and unit kind tests as curse row conditions
- [ ] #2 Curse ladder by boss kind as data, tests on two builds
- [ ] #3 Corpse Explosion radius from the skill level, army full rule
- [ ] #4 Bone Spirit and Bone Prison drivers through skb-unsupported
- [ ] #5 Mage max raised or confirmed by one census run
<!-- AC:END -->
