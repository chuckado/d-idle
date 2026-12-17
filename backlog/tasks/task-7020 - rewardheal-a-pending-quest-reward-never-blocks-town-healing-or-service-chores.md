---
id: TASK-7020
title: 'rewardheal: a pending quest reward never blocks town healing or any service chore'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-07T13:00:00Z'
updated_date: '2026-12-07T13:00:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 734000
card: "rewardheal"
no_milestone: "owner decision fix (2026-12-07 chat)"
branch: agent/rewardheal
lane: next
verified: U
ship: on
allow-adr: true
owns:
  - "internal/town/rewardhold.go"
  - "internal/town/rewardhold_test.go"
  - "internal/town/rewardheal_test.go"
  - "internal/town/town.go"
  - "internal/town/npc.go"
  - "internal/town/chores.go"
  - "internal/bot/rewardhold.go"
  - "internal/bot/rewardheal_test.go"
  - "internal/bot/healholdtap_test.go"
  - "internal/bot/goal.go"
  - "internal/bot/questboard.go"
  - "internal/questspec/questspec.go"
  - "cmd/d2bot/adapters.go"
  - "cmd/d2bot/mercwire.go"
  - "docs/questboard.md"
  - "docs/live1.md"
  - "docs/decisions.md"
evidence: "go vet + go test -p 1 internal/town, internal/bot, internal/task on the worker host at nice 19; offline only"
result: "The town reward hold (openNPC ErrRewardHold, HealHeld, SetRewardHold) and the low life gate's hand-in-first branch from #2346 are removed: the town heals, shops, repairs, stashes, identifies and gambles at an NPC that owes the player a quest reward. The player's claim path is unchanged (step executor and claim list refuse the bot's claim talk; the Hand in tap lifts it). Class-agnostic, no knob. Tests on Paladin and Sorceress (bot: 64% life in town with the Cain report at Akara heals and keeps the reward held; town sim: Akara heals and sells). NOT verified live: whether the heal contact pays the reward in passing (live1 L4)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-07 (chat): a pending quest reward never blocks the hero from healing in town; the reward stays the player's to claim. Earned Paladin runs stood at 64% life for 30 virtual minutes because the heal at Akara was skipped while she owed the Cain report reward. Done when: no service chore is skipped for a pending reward, the bot still never claims a player reward, and tests on two classes pin it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Town never refuses an NPC because a quest reward waits (heal, potions, repair, shop, stash, identify, gamble)
- [x] #2 Player claim path intact: executor and claim list refuse the bot's claim talk, the Hand in tap still works
- [x] #3 Tests on Paladin and Sorceress: 64% life in town with Akara owing a reward heals and shops, reward stays unclaimed, no change without a reward
- [x] #4 Docs (questboard.md, live1.md) and one decisions.md Current truth line
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
