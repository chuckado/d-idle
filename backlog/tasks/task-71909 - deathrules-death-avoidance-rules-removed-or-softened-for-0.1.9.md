---
id: TASK-71909
title: 'deathrules: death-avoidance rules removed or softened for 0.1.9'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T04:15:00Z'
updated_date: '2026-12-15T21:23:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 68716000
card: "deathrules"
no_milestone: "HELD 0.1.9 branch, never queued"
branch: agent/land019-p5
lane: next
verified: offline
evidence: "merged via queue #3158 (commit fe79d32, 2026-12-13); not verified live"
owns:
  - "internal/bot"
  - "internal/env"
  - "internal/questboard"
  - "data/questboard/act1.json"
  - "data/darklaunch"
  - "docs/knobs.md"
exclusive: []
result: "HELD 0.1.9, not live-verified (offline unit tests on the worker host, bot/env/questboard/task/plandata/knobdump green). effcfg --app --check hash bfaf8094fdc6 -> 4d96b7722a05. Default changes: route.kitRelaxMin 30 -> 5 (R1), bot.repeatSiteEscalate 1 -> 0 (R11), quests.andarielGateLevel 0 -> 11 (R4, row default-on), data/questboard/act1.json andariel autoRetry.levels 2 -> 1 (R5, max 3 kept). Code, no knob: R2 road gate never asks the Andariel profile (kitPlanFor, shop and boss gate keep it), R3 leanHero false from clvl 13 (leanFarAreas removed). Build-specific data: none in Go; gate level is a knob, retry is quest data."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-11 (death is inevitable): remove R2 and R3, soften R1, R5, R11, drop the clvl 18 Andariel gate (R4), for the HELD 0.1.9 stack. Done when: each rule changed with a Sorceress and Paladin test, the old and new defaults are in the result, and the new effcfg hash is reported.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 R2 R3 R1 R5 R11 R4 each changed with a Sorceress and Paladin test
- [x] #2 new defaults table and effcfg hash in result
<!-- AC:END -->
