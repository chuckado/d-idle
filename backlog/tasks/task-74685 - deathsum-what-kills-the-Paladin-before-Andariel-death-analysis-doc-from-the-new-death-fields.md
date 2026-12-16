---
id: TASK-74685
title: >-
  deathsum: what kills the Paladin before Andariel (death analysis doc from the
  new death fields)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T21:12:00Z'
updated_date: '2026-12-16T21:33:00Z'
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
result: "docs/probes/deathsum-2026-12-16.md: 39 deaths (6108: 22, 6109: 17) read from the logs; Cathedral 18, killers ordinary packs (Dark One minions of Dark Shamans, Wraith, Ghoul, Tainted), crowd damage 15 to 30 life/s against a 5.9 life/s Minor Healing cap; 6 ranked U proposals. Docs only, not verified live (no game); runs may still have been going"
evidence: "python reading of both bot.log files (16:13 EST, 619,625 and 392,059 lines), levels/monstats/monlvl tables from the worker's extracted game tables, cheats.jsonl read (runstart only)"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the next bot-fix card. Refresh when 6108/6109 and the Sorceress night run end. zonepick 74618 stays held; potiontier is not a card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc from the death lines of seeds 6108/6109: area names from the game's own table, per-area counts, killers, life10s/5s/1s curve, potions60s/beltHP/packHP, V/U tags
- [x] #2 checks whether a 64% to 0 drop in 10 s fits pack damage that Minor Healing (45 life over about 7.7 s, V fid-potions Q2-Q3) cannot outheal, says what the data supports; ends with a ranked safety-layer proposal (escape/retreat/town-portal thresholds, clear-from-distance, chokepoint), each U, no code
<!-- AC:END -->
