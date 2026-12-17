---
id: TASK-50900
title: 'tapskip: stand-in tapper gives up an optional quest after two parks'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T01:36:00Z'
updated_date: '2026-12-15T20:49:00Z'
labels:
  - bot
  - bot-fix
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 50900000
card: "tapskip"
branch: agent/w-tapskip
lane: next
verified: U
evidence: "merged via queue #2837 (commit 93408ca, 2026-12-11); not verified live"
result: "Harness only (cmd/d2scenario). Tapper gives up a kind-optional quest (data/questboard) after 2 Stop parks, logs tap: skipped optional quest NAME after N parks; required quests keep the 8-stop limit. TestTapperGivesUpAnOptionalQuestAfterTwoParks FAILS on the old tapper (after the second park the optional quest must stay untapped: start malus); TestTapperKeepsRetryingARequiredQuestToTheLimit is a regression guard and passes on both. Rearm and parked-head tests moved to required quests. Not verified live."
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Optional quest parked twice is never tapped again; log line written
- [x] #2 Required quest keeps the Stop limit
<!-- AC:END -->
