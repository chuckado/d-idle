---
id: TASK-74351
title: 'land019claim: a known merc clears the open Rogue claim order'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T00:59:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 68732000
card: "land019claim"
no_milestone: "0.1.9 stack landing (land019, owner go 2026-12-12)"
branch: agent/land019-p3
lane: next
verified: U
evidence: "merged via queue #3155 (commit 8d131ac, 2026-12-13); not verified live"
owns:
  - "internal/bot/leveling.go"
  - "internal/bot/mercclaim_test.go"
exclusive: []
contracts: []
result: "Stack019 step 17 on main's rogueClaimStep (mercplayer2 already merged, its gate switch kept): a known merc clears MercClaimOrder; TestRogueClaimManualWaitIsLoggedAndKnownMercClearsTheOrder (Sorceress, Paladin) fails on old code at the order check. Package tests green locally at nice 19 on the worker host; offline only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 piece tests green on the worker host
<!-- AC:END -->
