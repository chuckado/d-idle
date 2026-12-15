---
id: TASK-7200
title: 'rewardpaid: the feed says when a town service paid a pending reward in passing'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-07T13:00:00Z'
updated_date: '2026-12-07T13:00:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
dependencies: []
priority: high
ordinal: 734000
card: "rewardpaid"
no_milestone: "owner decision 2026-12-07 popup"
branch: agent/rewardpaid
lane: next
verified: U
ship: on
owns:
  - "internal/bot/rewardhold.go"
  - "internal/bot/rewardheal_test.go"
  - "internal/bot/stepexec.go"
  - "internal/bot/goal.go"
  - "internal/bot/farm.go"
  - "internal/bot/death.go"
  - "internal/bot/leveling.go"
  - "internal/bot/task.go"
  - "internal/goals/runner.go"
  - "internal/watch/whyline.json"
  - "internal/watch/whyline.go"
  - "internal/watch/whyline_test.go"
  - "internal/watch/bridge.go"
  - "internal/watch/returnscreen.go"
  - "docs/live1.md"
  - "docs/town.md"
evidence: "go vet + go test -p 1 internal/town, internal/watch, internal/bot, internal/goals on the worker host at nice 19; offline only"
result: "Town chores now go through Runner.townChores: when the held-reward set (claim: player quests cleared) shrinks across a chore run, one goals.EvRewardPaid per quest is emitted; the watch bridge posts one feed line from the whyline.json feed template ('<NPC> paid your reward for <quest> while healing.', NPC name from the questspec step target, quest title from the quest table) and the away log adds a reward_paid event shown as a Reward paid moment on the return card. No class or NPC literal in Go. Tests on Paladin and Sorceress (one event with a reward paid, none without; heal path unchanged). NOT verified live (whether the heal pays the reward is live1 L4, unverified)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-07 (popup): the hero heals at the reward NPC whenever it needs to, and when that contact pays a pending reward the player sees it in the feed. Done when: one plain feed line and one return-card moment per paid reward, none otherwise, the Hand in tap path unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A reward paid during a town chore run emits one feed line with NPC and quest named from data
- [x] #2 The return card lists it as a Reward paid moment
- [x] #3 Tests on Paladin and Sorceress: reward paid gives one event, no reward gives none
- [x] #4 docs/live1.md L4 and docs/town.md updated
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
