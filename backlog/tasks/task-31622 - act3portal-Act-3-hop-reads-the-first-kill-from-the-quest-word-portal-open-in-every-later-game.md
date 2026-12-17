---
id: TASK-31622
title: >-
  act3portal: Act 3 hop reads the first kill from the quest word (portal open in
  every later game)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T17:06:00Z'
updated_date: '2026-12-15T20:45:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 30721000
card: "act3portal"
no_milestone: "ad hoc fix"
branch: agent/act3portal
lane: next
verified: U
evidence: "merged via queue #2728 (commit 47f86e5, 2026-12-10); not verified live"
owns:
  - "internal/task/act3.go"
  - "internal/task/act3_test.go"
  - "internal/task/act3town_test.go"
  - "internal/quest/hops.go"
  - "internal/quest/act3.go"
  - "data/questboard/act3.json"
  - "docs/questboard.md"
  - "docs/act3.md"
exclusive: []
contracts: []
result: "The Act 3 hop reads the first kill from the hero quest word (V decomp62), not the kill of this game: a restarted hero in Durance 3 takes the red portal with no second fight, from town it walks back first. Board blurb, docs and three stale comments corrected. Tests: Paladin and Sorceress worlds (restart in Durance 3, restart in town, no first kill, already in Act 4); farming never hops (act34auto test). Effective config unchanged. Not verified live. Stacked on act34auto and act3town (queued)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
decomp62 V: the portal is open from level creation once the first kill set quest word bit 0. Done when the three stale comments/logic are fixed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hop reads first kill from the quest word; restart after first kill takes the portal with no second fight (Paladin and Sorceress)
- [x] #2 Board blurb says automatic after first kill, any time after, never while farming
- [x] #3 effcfg hash bfaf8094fdc6 unchanged
<!-- AC:END -->
