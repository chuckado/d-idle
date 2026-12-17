---
id: TASK-2124
title: 'kolbotpaladin: doll avoidance, Holy Bolt filter, travel aura, Redemption condition, Vengeance'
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
ordinal: 748000
card: "kolbotpaladin"
branch: agent/kolbotpaladin
lane: next
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "internal/combat/aura.go"
  - "internal/combat/aura_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Paladin rules from Attacks/Paladin.js: dodge point away from dolls for Blessed Hammer (313-327), Holy Bolt hurts undead only (Attack.js:2274-2300), Smite never walks (284), Redemption after a clear when life or mana is under 50 percent with more than 2 corpses near (140-165), Conviction counted in the immune check (Attack.js:2320-2336), Vigor while running (Config.Vigor, Cfg:712), Cleansing when poisoned (SoloPlay PaladinAttacks.js:185). The zealer build already lists Fanaticism, Redemption (life only) and Vengeance as data. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Travelling aura condition as data (skill review gap 9)
- [ ] #2 Redemption row gains mana and corpse count conditions
- [ ] #3 Holy Bolt gets an undead only target filter
- [ ] #4 Blessed Hammer doll avoidance as a row; Smite no walk flag
- [ ] #5 Vengeance driver from none after a Proving Ground row
<!-- AC:END -->
