---
id: TASK-74685
title: 'deathsum: what kills the Paladin before Andariel (death analysis doc from the new death fields)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-16T21:12:00Z'
labels:
  - docs
  - research
  - lane-bot
milestone: m-19
dependencies: []
priority: medium
ordinal: 68908000
card: "deathsum"
branch: agent/deathsum
lane: next
verified: U
owns:
  - "docs/probes/deathsum-2026-12-16.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the next bot-fix card. Refresh when 6108/6109 and the Sorceress night run end. zonepick 74618 stays held; potiontier is not a card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 doc from the death lines of seeds 6108/6109: area names from the game's own table, per-area counts, killers, life10s/5s/1s curve, potions60s/beltHP/packHP, V/U tags
- [ ] #2 checks whether a 64% to 0 drop in 10 s fits pack damage that Minor Healing (45 life over about 7.7 s, V fid-potions Q2-Q3) cannot outheal, says what the data supports; ends with a ranked safety-layer proposal (escape/retreat/town-portal thresholds, clear-from-distance, chokepoint), each U, no code
<!-- AC:END -->
