---
id: TASK-45700
title: >-
  wpark: a parked hero runs no queued vault errands and the park hint keeps Tap
  Start
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T23:30:00Z'
updated_date: '2026-12-15T20:53:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 45700000
card: "wpark"
no_milestone: "owner decision 2026-12-10 (park findings #2778)"
branch: agent/w-park
lane: next
verified: U
evidence: "merged via queue #2878 (commit c0af8e0, 2026-12-11); not verified live"
controls: none
owns:
  - "internal/bot/goal.go"
  - "internal/bot/playcapsynth_test.go"
  - "internal/watch/glance.go"
  - "internal/watch/glance_test.go"
  - "internal/watch/orders.go"
  - "cmd/d2bot/playcapsynth_test.go"
  - "internal/watch/playcapsynth_test.go"
  - "docs/probes/park-synthetic-2026-12-10.md"
  - "backlog/tasks/task-44902 - parksynth-synthetic-checks-of-the-60-minute-park-Neo-checklist-item-10.md"
exclusive: []
result: "Parked hero: the chores trip's settle stage skips VaultKeep.Run while capParked (queued Keep/Identify/Sell/Equip wait for a tap). Need sub line limit 120 -> 200 (longest park hint 169) and a word-boundary cut with an ellipsis. Red before: TestParkedChoresTripDoesNotRunQueuedVaultErrands (runs 1, want 0), TestCleanNeedSubKeepsParkHintAndCutsAtWord (hint cut at 'in the'). Fakes only; not run live."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-10, a parked hero runs nothing queued; and 29 of 31 park hints were cut at 120 characters, losing Tap Start for about 8 quests. Done when: both fixed with tests that fail on the old code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 goal.go stage 2 skips the vault keeper while parked
- [x] #2 Need sub line keeps the whole park hint; longer text is cut at a word with an ellipsis
- [x] #3 New tests red on old code (Paladin and Sorceress for the bot test); parksynth tests still pass
<!-- AC:END -->
