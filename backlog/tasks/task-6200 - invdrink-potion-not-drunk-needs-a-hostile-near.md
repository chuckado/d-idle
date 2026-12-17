---
id: TASK-6200
title: 'invdrink: potion-not-drunk needs a hostile near'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T11:30:00Z'
updated_date: '2026-12-07T11:30:00Z'
labels:
  - bot
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 735000
card: "invdrink"
no_milestone: "invariant false positive on idle hurt hero"
branch: agent/invdrinkfix
lane: next
verified: U
owns:
  - "internal/bot/invariants.go"
  - "internal/bot/invariants_test.go"
  - "internal/bot/goal.go"
  - "docs/invariants.md"
evidence: "go vet and go test -p 1 ./internal/bot on the worker host; no live run"
result: "potion-not-drunk counts only with a hostile near now or seen near within 5 s (row field Recent); idle hurt hero (hostiles=0, life 49% under line 50%) no longer fires, a fight with no drink still does, tested on the Sorceress and Paladin heroes. Not verified live. Finding: the same run (job 76af5b) also had a real hit with hostiles=3 at life 43% during a quest travel step (the quest step preempted the fight, the drink did not fire); that stays a hit and needs its own card."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: fresh earned runs went RED on a hard potion-not-drunk hit with hostiles=0 (idle hurt hero regenerating). Done when: the row needs a hostile near and the fight case still fails.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 invariant needs a hostile near now or within Recent seconds
- [x] #2 tests: idle 49% passes, fight fails, two classes
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
