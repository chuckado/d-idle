---
id: TASK-1659
title: 'tables5: default tables for the five classes without a v2 table'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T19:58:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 744000
card: "tables5"
branch: agent/tables5
lane: waiting-owner
lane_note: "owner decision needed, recorded as a question in the card"
evidence: docs/research/default-tables-five-classes-2026-12.md
verified: U
owns:
  - "docs/research/default-tables-five-classes-2026-12.md"
exclusive: []
result: "Research doc; nothing built or run. Owner decision (popup, 2026-12-14): fix the five defaults now from the existing guide tables. Per class table, gap list and proposed cards in docs/research/default-tables-five-classes-2026-12.md; Barbarian already merged (TASK-1654), Necromancer stays summoner, others need one-row or profile cleanups. Owner popups 2026-12-14: Necromancer keeps the summoner default (caster table opt-in); Druid buys Cyclone Armor; new -v2 files with freshBuild entries; Barbarian second weapon HELD under the Freeze. Cards: necrodefault, necrocaps, drudefault, barbdead, amazondead, assfade (T3 has no card)."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Only the Sorceress (sorceress_normal30_atk) and Paladin (paladin-normal30-v2) have a v2 fresh table; the other five use gear.DefaultBuild. Necromancer default is the summoner table (summon caps tagged U), opt-in alternative necromancer_leveling_normal30 follows Maxroll (review section 3).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Owner decision (review section 7 point 3): fix the five defaults now from existing guide tables or wait for each class's proof run
- [x] #2 Per class (Necromancer first, then Barbarian, Druid, Amazon, Assassin): which table, which guide, the gap list from card tablecover
<!-- AC:END -->
