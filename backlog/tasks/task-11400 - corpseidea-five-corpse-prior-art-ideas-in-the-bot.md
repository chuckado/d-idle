---
id: TASK-11400
title: 'corpseidea: five corpse-retrieval prior-art ideas in the bot'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T20:45:00Z'
updated_date: '2026-12-07T20:45:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 736000
card: "corpseidea"
no_milestone: "follows corpseprior (TASK-11230)"
branch: agent/corpseidea
lane: next
verified: U
owns:
  - "internal/bot/corpsereset.go"
  - "internal/bot/corpseprior_test.go"
  - "internal/bot/deathlog.go"
  - "internal/bot/observe.go"
evidence: "go vet and go test -p 1 ./internal/bot on the worker host at nice 19; offline fakes only, nothing run live"
result: "Five ideas of docs/research/priorart/corpse-retrieval-prior-art-2026-12-07.md: (1) a not-found corpse click in the first 3 game seconds in town is not a try; (2) nudge to a free ring cell after a failed click; (3,5) after a town pickup baseline, needBuff and a fighter Buff (state and timers) before leaving town; (4) one 'death summary' line per death, both modes, mode only in the text. No threshold reads hardcore, no SoloPlay chicken lines. Class-neutral (Sorceress and Paladin tests). NOT verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner rule, adopt proven prior-art ideas first, verify no regression after. Done when: tests for Sorceress and Paladin pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Load grace, nudge, post-pickup buff and death summary line implemented with tests on two classes
- [x] #2 No threshold changed per mode
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
