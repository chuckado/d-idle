---
id: TASK-74612
title: >-
  levelwall: why clvl 17 to 18 takes 500 to 1500 game minutes, xp per minute by
  zone (research)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T16:15:00Z'
updated_date: '2026-12-16T17:02:00Z'
labels:
  - docs
  - research
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 68863000
card: "levelwall"
branch: agent/levelwall
lane: next
verified: U
owns:
  - "docs/probes/levelwall-2026-12-16.md"
exclusive: []
contracts: []
result: "research doc written from the run logs; offline analysis only, no live run (not verified live; reads existing earned run logs)"
evidence: "python over five bot.log files read on the worker host; sampled minutes by area vs area summary XP closes to within 2 percent of the 68,900 XP per level; docs/probes/levelwall-2026-12-16.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: a zone-choice data card to be filed from this doc. Why: Source: docs/probes/earned-andariel-treatment-2026-12-16.md. Goal: Act 1 reads 8 of 10 earned Andariel kills per class on the shipping engine (decisions.md 2026-12-14 order of work). clvl 17 to 18 took 984, 685, 492, 1492 and 855 game minutes on five seeds; the 6100 VOID is partly this wall. Run dirs under the night-2026-12-16.run1 cache folder of the worker host.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc gives xp per game minute by zone at clvl 17 and 18 from the run dirs and areaxp data, tags V/U, and a zone-choice recommendation
<!-- AC:END -->
