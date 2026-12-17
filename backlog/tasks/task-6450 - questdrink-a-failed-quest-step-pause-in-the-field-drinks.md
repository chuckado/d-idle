---
id: TASK-6450
title: 'questdrink: a failed quest board step spends its time in a watched pause, so the hero drinks during quest travel'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T12:00:00Z'
updated_date: '2026-12-07T12:00:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 735150
card: "questdrink"
no_milestone: "found on the earned Paladin run seed 2603 (job 20261207-051716-146c13-76af5b, invariant potion-not-drunk)"
branch: agent/questdrink
lane: next
verified: U
ship: on
owns:
  - "internal/bot/questboard.go"
  - "internal/bot/goal.go"
  - "internal/bot/questdrink_test.go"
evidence: "job 76af5b bot.log 05:33:10 EST: Catacombs Level 3, chain quest, step 'Quest: Tools of the Trade', the step failed at once every tick (parked later: 'nav: no exit to that level: level 27 from 26'); ticks exactly 5000 ms of virtual time apart with no other line, status stuckFor rising, hostileNear 7, life 105/242 (43 %), safety fact 1, arbiter shadow 'would choose survive/drink', no reflexDrinks/safetyN in the minute lines; invariant potion-not-drunk for=10s and for=70s hostiles=3 beltHP=5."
result: "Cause: boardRun spent the failure gap of a failed step (boardFailGap/3 = 5 s) with a blind r.e.Clock.Sleep. The step itself ran too briefly for the action guard to look (it first reads after bot.watchMs), and the sleep is outside any action, so under the lockstep clock the game ran 5 s per tick with nobody reading life; the watched loop pause of potionpause (fieldpause.go) did not cover this sleep. Fix: the spend is now r.pause (watched in the field: drink at combat.potionGapMs, portal, chicken; plain sleep in town), same game time so the failure gap still elapses. Same fix for the low-life wait (goal.go lowLifeWait, blind WatchMs sleep in the field). Checked: waypoint walks, shop/town walks and corpse runs run inside r.do with the guard; the other blind sleeps in internal/bot are inside actions, in town, or restarts. Build-specific part: none. Tests: TestBoardFailSpendInFieldDrinks, TestBoardFailSpendNoFailOrTown, TestLowLifeWaitInFieldChickens (Paladin and Sorceress). Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the earned Paladin (seed 2603) sat at 43 % life under a 50 % drink line with 3 to 7 hostiles near and 5 healing potions in the belt for 70 s during the quest step Tools of the Trade: no drink. Done when: the survive/drink/chicken check runs while a failing quest step spends its time in the field, tested on two classes, shipped on.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A failed board step's time spend in the field runs the safety check (drink, portal, chicken) and still spends the full gap
- [x] #2 The low-life wait in the field runs the safety check
- [x] #3 Tests on Paladin and Sorceress
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
