---
id: TASK-74439
title: >-
  earnedrogue: stand-in player takes the free Rogue (merc:claim row) in earned
  runs
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T03:20:00Z'
updated_date: '2026-12-15T22:33:00Z'
labels:
  - bot
  - bot-fix
milestone: m-26
dependencies: []
priority: high
ordinal: 68757000
card: "earnedrogue"
branch: agent/earned-rogue
lane: next
verified: U
evidence: "merged via queue #3248 (commit 8f35972, 2026-12-14); not verified live"
owns:
  - "cmd/d2scenario/tapmerc.go"
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "tools/macsoak.sh"
  - "internal/bot/leveling.go"
  - "internal/bot/mercclaim_test.go"
  - "internal/task/claim.go"
  - "internal/task/mercmanual_test.go"
  - "internal/env/tuning_merc.go"
  - "docs/merc-wire.md"
  - "docs/automation-unlocks.md"
exclusive: []
contracts: []
result: "Owner 2026-12-14: an untended hero claims the free Blood Raven Rogue by itself. rogueClaimStep and task.ClaimNeeded no longer gate on merc.auto 0 (merc.enabled, the quest word, the known-merc check and MercClaimOrder stay; paid hire and revive stay player-managed). The merc:claim row and /api/merc/claim stay. The scenario tapper and the macsoak stand-in also tap the row. AMENDS ADR 0036 item 1 / the 2026-12-10 merc.auto decision (ADR text is the owners to edit). Offline only (Sorceress and Paladin tests), not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The scenario tapper taps the merc:claim needs row (Take her) when the glance lists it, once per 5 virtual minutes
- [x] #2 tools/macsoak.sh SOAK_TAP_S stand-in posts /api/merc/claim when the row is listed
- [x] #3 Offline test with a fake glance; the bot-side claim (Paladin and Sorceress, merc.auto 0 order) is covered by internal/bot/mercclaim_test.go
<!-- AC:END -->
