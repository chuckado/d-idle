---
id: TASK-1606
title: 'sorcstats: Sorceress stat point research'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T03:54:00Z'
labels:
  - bot
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 731000
card: "sorcstats"
branch: agent/sorcstats
lane: next
verified: offline
result: "Research doc: players put 0 Energy, Strength just enough for gear (Maxroll table: Strength at clvl 11-13 and 17-21, about 47 by clvl 21), rest Vitality; the bot default has 24 Energy and Strength 10 until clvl 25. Recommendation: no stat-row change until the equip step wears body armour, then 2 Strength early plus the clvl 11-13 bracket, retest Energy. Sources V (Maxroll, Arreat Summit, Amazon Basin) and S/U (Icy Veins 403, Reddit timed out, D2R pages not classic). No live run; docs only."
evidence: "docs/research/sorceress-stats-2026-12-03.md; read maxroll.gg sorceress-leveling, blizzard-fireball-sorceress, lightning-sorceress, classic.battle.net sorceress pages, build-sorceress_normal30*.json, docs/probes/sorceress-strength-2026-12-03.md"
owns:
  - "docs/research/sorceress-stats-2026-12-03.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner doubts the default Sorceress stat plan (Energy, Strength 10). Done when: the research doc compares guides with the bot and recommends.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research doc committed with V/S/U tags and a recommendation
<!-- AC:END -->
