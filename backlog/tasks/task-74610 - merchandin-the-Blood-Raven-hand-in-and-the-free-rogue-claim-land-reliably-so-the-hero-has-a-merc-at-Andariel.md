---
id: TASK-74610
title: >-
  merchandin: the Blood Raven hand-in and the free rogue claim land reliably so
  the hero has a merc at Andariel
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T16:14:00Z'
updated_date: '2026-12-16T17:14:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: high
ordinal: 68861000
card: "merchandin"
branch: agent/merchandin
lane: next
verified: U
owns:
  - "internal/bot/leveling.go"
  - "internal/bot/mercclaim_test.go"
  - "internal/bot/runner.go"
  - "internal/bot/task.go"
  - "internal/bot/roguclaim_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. Cause: the scenario tapper drops Sisters' Burial Grounds as optional after 2 parks, so Blood Raven was never killed on 6104; fix: the bot's own Blood Raven errand in LevelTo (mercDebtStep)."
evidence: "6104 bot.log/taps.log read on the worker host; go test -p 1 ./internal/bot (TestMercDebtStepKillsBloodRaven, Paladin and Sorceress). owns widened inside the bot lane to runner.go (loop field) and task.go (one-line hook in LevelTo); no goal.go edit."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Source: docs/probes/earned-andariel-treatment-2026-12-16.md. Goal: Act 1 reads 8 of 10 earned Andariel kills per class on the shipping engine (decisions.md 2026-12-14 order of work). 6102 (the only kill) had a live merc at all 8 zone entries; 6104 never handed in Blood Raven and had no merc at 17 entries; 6101 none at 23 of 25 runs; 6100 none after minute 1982. Widen owns inside the bot lane if the claim code is elsewhere.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the cause of 'free rogue claim blocked: Blood Raven quest word below cleared' on seed 6104 (344 lines, two start/stop blood_raven pairs, no handin) is found in the bot logs and fixed
- [x] #2 test on two builds (Paladin, Sorceress); card result says merged, not verified live unless an earned run shows a merc at Andariel
<!-- AC:END -->
