---
id: TASK-2128
title: 'kolbotdruid: Volcano, Armageddon, Hurricane drivers, vines, Tornado jitter, animal counts'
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
ordinal: 752000
card: "kolbotdruid"
branch: agent/kolbotdruid
lane: next
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "internal/combat/aim.go"
  - "internal/combat/aim_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Druid rows from Attacks/Druid.js and SoloPlay DruidAttacks.js: Tornado aimed with a random 2 either side (154-162), Hurricane and Armageddon rebuffs (30-32, 38-40), one vine (Precast.js:572-574), raven count min(level, 5) (SkillData.js:956). druid/elemental already lists Volcano, Armageddon, Hurricane and the vine group. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Aim offset row for Tornado with jitter
- [ ] #2 Drivers for Volcano, Armageddon, Hurricane and the vine names confirmed through skb-unsupported
- [ ] #3 Animal counts changed from U to S or V after one census run
<!-- AC:END -->
