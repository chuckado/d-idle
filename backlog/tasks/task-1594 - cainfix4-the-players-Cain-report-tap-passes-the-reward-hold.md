---
id: TASK-1594
title: 'cainfix4: the player''s Cain report tap passes the reward hold'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T01:34:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 729000
card: "cainfix4"
branch: agent/cainfix
lane: next
owns:
  - "internal/bot/rewardhold.go"
  - "internal/bot/rewardhold_test.go"
  - "internal/bot/runner.go"
  - "internal/bot/questboard.go"
  - "docs/probes/cainfix4-2026-12-03.md"
  - "internal/bot/goal.go"
  - "internal/town/rewardhold.go"
  - "internal/town/rewardhold_test.go"
  - "internal/town/chores.go"
  - "cmd/d2bot/adapters.go"
  - "cmd/d2bot/mercwire.go"
exclusive: []
contracts: []
result: "Cause: the reward hold (ErrRewardHold) refused the player hand-in tap at Akara, a heal-trip loop at the held healer starved the tap, and the board approach walk deadlocked it. Fixed (tap lifts the hold, no heal trip or walk at a held NPC); verified in the Proving Ground: Blood Raven snapshot resumed, Cain report handed in, cain split captured (EARNED, writes after start 0). Smith split NOT reached: the Malus boss run parks (boss left the route or arena), a separate bug."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hand-in tap lifts the reward hold; test with two classes
- [x] #2 Resume from Blood Raven snapshot passes Cain
- [ ] #3 Smith split reached (live PG)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
