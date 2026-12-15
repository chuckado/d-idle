---
id: TASK-30512
title: >-
  act34auto: Act 3 to 4 hop starts by itself after the first Mephisto kill, not
  while farming
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T16:20:00Z'
updated_date: '2026-12-15T20:43:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 29401000
card: "act34auto"
no_milestone: "owner exception 2026-12-10, held for the 0.1.8 set"
branch: agent/act34auto
lane: next
verified: U
evidence: "merged via queue #2692 (commit 329ccf1, 2026-12-10); not verified live"
result: "autoStart firstKill added (def.go loader, auto.go candidate, desk rows); act3_done uses it; AutoInput.Farming set from runs goals, loot farm and gold farm. V unit tests Paladin and Sorceress (questboard); not verified live (U: portal only in the kill game). effcfg hash unchanged bfaf8094fdc6 (data/questboard is not in it, V effcfg --app --check). Held for 0.1.8."
owns:
  - "data/questboard/act3.json"
  - "internal/questboard/auto.go"
  - "internal/questboard/auto_hop_test.go"
  - "internal/questboard/def.go"
  - "internal/questboard/desk.go"
  - "internal/bot/actgate.go"
  - "internal/bot/questboard.go"
  - "docs/questboard.md"
  - "internal/watch/testdata/quests/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 autoStart firstKill policy and farm exemption, tests for Paladin and Sorceress
- [x] #2 docs/questboard.md says it
<!-- AC:END -->
