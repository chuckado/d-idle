---
id: TASK-74439
title: 'earnedrogue: stand-in player takes the free Rogue (merc:claim row) in earned runs'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T03:20:00Z'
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
owns:
  - "cmd/d2scenario/tapmerc.go"
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "tools/macsoak.sh"
exclusive: []
contracts: []
result: "Root cause: with merc.auto 0 (app preset, ADR 0036 amended 2026-12-10) the free Rogue is the player Take-her verb and no stand-in tapped it, so earned runs had no merc. The scenario tapper and the macsoak stand-in now tap the merc:claim row. Offline only, not verified live (U)."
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
