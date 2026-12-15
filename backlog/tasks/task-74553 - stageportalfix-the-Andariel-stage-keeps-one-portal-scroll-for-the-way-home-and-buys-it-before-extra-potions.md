---
id: TASK-74553
title: >-
  stageportalfix: the Andariel stage keeps one portal scroll for the way home
  and buys it before extra potions
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T14:42:00Z'
updated_date: '2026-12-15T22:41:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 68827000
card: "stageportalfix"
no_milestone: "fix from docs/probes/andariel-stage-portal-2026-12.md"
branch: agent/stagefix2
lane: next
verified: U
evidence: "merged via queue #3339 (commit 78012ef, 2026-12-15); not verified live"
owns:
  - "cmd/d2bot/bossstage.go"
  - "cmd/d2bot/bossstage_test.go"
  - "cmd/d2bot/d2dwire.go"
  - "cmd/d2bot/boss.go"
  - "internal/boss/types.go"
  - "internal/boss/encounter.go"
  - "internal/town/chores.go"
  - "internal/town/shop.go"
  - "internal/boss/stagecasts_test.go"
  - "internal/town/stagescroll_test.go"
  - "cmd/d2drill/portal_copy.go"
exclusive: []
contracts: []
result: "merged, NOT verified live (no live run of the stage, shop order or log). View.TPCasts (boss.View); stageUp skips the staging portal at one cast; the stage kit (Antidotes > 0) buys its spare scroll before bulk potions and ignores the poor-character one-scroll cap (shop.go buyScrolls keepSpare); d2dTown.ToTown logs nearestPortal and casts. Build-specific: nothing; the shop test runs Sorceress and Paladin."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/andariel-stage-portal-2026-12.md (merged): 19 stage trips ended on ErrNoPortal because the staging cast used the only scroll and the hero could not afford another. Owner 2026-12-15: fix first, re-run the earned check after. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the boss View carries a portal cast count; stageUp does not spend the last cast on the staging portal (note 'staging portal skipped (one cast left)'), tested with 0, 1 and 2 casts for two builds (Sorceress and Paladin)
- [x] #2 the shop plan buys the portal scroll up to TPScrollTarget before potions beyond the first column, tested in internal/town; d2dTown.ToTown logs the nearest portal distance and scroll count when it falls through
- [x] #3 go test -count=1 -short -p 1 passes for ./internal/boss ./internal/town ./cmd/d2bot; GOOS=windows go vet for the same; result says merged, not verified live
<!-- AC:END -->
