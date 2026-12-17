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
verified: U
partial: true
partial_reason: "AC5 Vengeance driver is not built; no live proof of the rows"
result: "merged, not verified live. Delivered by palskills outside this card's owns paths: skill rows as profile data (internal/combat/skillrows.go, classdata/profiles.json) give Holy Bolt an undead-only filter, Smite noWalk, Blessed Hammer keepFromExploders 4 (doll hold-off); aura rows (aura.go) carry Travel, WhenPoisoned, RestManaPct and MinCorpses conditions (Redemption at life under 50 with 3 corpses). Source tags S/U in the rows. Vengeance driver (AC5) needs a Proving Ground row first and is open. Not run on a live hero."
evidence: "internal/combat/skillrows_test.go TestHolyBoltUndeadOnly, TestRowKeepAndNoWalk; internal/combat/auraconds_test.go (Travel, MinCorpses on Redemption); commit 66fc68c5c palskills"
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
- [x] #1 Travelling aura condition as data (skill review gap 9)
- [x] #2 Redemption row gains mana and corpse count conditions
- [x] #3 Holy Bolt gets an undead only target filter
- [x] #4 Blessed Hammer doll avoidance as a row; Smite no walk flag
- [ ] #5 Vengeance driver from none after a Proving Ground row
<!-- AC:END -->
