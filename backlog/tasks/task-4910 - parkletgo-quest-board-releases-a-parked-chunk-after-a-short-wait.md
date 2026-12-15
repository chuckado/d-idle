---
id: TASK-4910
title: >-
  parkletgo: the quest board releases a parked chunk after a short wait and
  moves on
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T23:30:00Z'
updated_date: '2026-12-07T03:57:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
dependencies: []
priority: high
ordinal: 734000
card: "parkletgo"
no_milestone: "owner decision 2026-12-06 (popup): a parked chunk must not hold the board"
branch: agent/parkletgo
lane: next
verified: U
ship: on
owns:
  - "internal/questboard/release.go"
  - "internal/questboard/release_test.go"
  - "internal/questboard/desk_release.go"
  - "internal/questboard/plan.go"
  - "internal/questboard/auto.go"
  - "internal/questboard/exec.go"
  - "internal/questboard/desk.go"
  - "internal/scenario/taps.go"
  - "internal/env/tuning_quests.go"
  - "internal/bot/questauto.go"
  - "internal/bot/actgate.go"
  - "internal/bot/questrelease.go"
  - "internal/bot/questboard.go"
  - "internal/bot/fix2_test.go"
  - "docs/questboard.md"
evidence: "job 20261206-200220-173a4b-f1fcec: tools_of_the_trade/malus parked (gave_up, route guard life 180, had 165) and held Andariel, the Cain scroll and the Countess for about 1.7 h"
result: "A parked head stops holding the board after quests.parkReleaseMin (10 min, ships on): internal/questboard/release.go closes the run like a Stop, writes a released record and a parkRelease event; other quests start under their unchanged readiness, gates and auto-start rules (Andariel auto-starts at clvl 20 right after the release in the tests). Back-off: the board retries a released chunk only when no auto candidate wants the board, after 10/20/40 min, then after quests.parkReleaseRetries (3) only on a level, worn-gear or gold change. Player Pause: nothing released or started; player Stop: never retried by the board (auto opt-in waits out the back-off); player Start clears the record. Offers say \"The board releases it in N min\"; rows carry cooling; the away card says \"Parked X (why). Moved on to Y.\"; the in-bot scripted tapper skips cooling rows. Not build-specific (no class data). Offline only, tests on Paladin and Sorceress; NOT verified live (the coordinator reruns the earned experiment)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a parked chunk is a live run and, with one quest live at a time, held the whole board (1.7 h in a fresh earned Paladin run). Done when: after quests.parkReleaseMin the board lets go of a park, other ready quests start under their unchanged gates, the released chunk is retried with a bounded back-off, and the player's Pause and Stop stay in charge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A parked head is released after quests.parkReleaseMin (default 10, ships on); the offer says when; Andariel starts when its gate is met
- [x] #2 Retry back-off (doubling wait, quests.parkReleaseRetries, then a level/gear/gold change); no starvation of other quests
- [x] #3 Player Pause releases and starts nothing; a player Stop is never retried by the board; the player's Start clears the record
- [x] #4 Away card line "Parked X (why). Moved on to Y."; tests on Paladin and Sorceress
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
