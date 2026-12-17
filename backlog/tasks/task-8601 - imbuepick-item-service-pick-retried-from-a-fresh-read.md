---
id: TASK-8601
title: 'imbuepick: an item-service pick the game ignores is retried from a fresh read of the pack'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T17:40:00Z'
updated_date: '2026-12-07T17:40:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 735000
card: "imbuepick"
no_milestone: "follows questbot"
branch: agent/imbuepick2
lane: next
verified: U
owns:
  - "internal/town/imbue.go"
  - "internal/town/imbue_test.go"
  - "internal/town/sim/input.go"
  - "internal/town/sim/sim.go"
evidence: "go vet and go test -p 1 ./internal/town/... ./internal/talk/... on the worker host; offline fake only"
result: "Earned Paladin seed 2605 (11:08): the Malus hand-in was taken, then Charsi's click imbue failed 3 times in 0.2 s ('did not change after the pick: Scepter'), parked 600 s; same in seed 2604 (Boots). That run predates the questbot verbs (9b5721e87): it ran the blind click flow, and the d2d dialog has no Imbue line (npc.go EntryImbue), so the click never reached the picker. Fix: itemService repeats the pick up to 2 times from a fresh read (item found again by id or as the unchanged item of its base) and the proof accepts the served item anywhere in the pack or hand; tests for the imbue (Sorceress, Paladin) and Larzuk sockets. NOT verified live. With quests.talkVerb on (default) the verb path is used instead; the click flow stays a fallback."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the click imbue flow gave up on the first swallowed pick. Done when: the pick is retried from a fresh read and the tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pick retried from a fresh read, proof accepts a moved or renumbered served item
- [x] #2 fake tests: imbue on two builds, Larzuk sockets, a pick that never lands still fails
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
