---
id: TASK-27312
title: 'placerwire: wire Keeper.Placer and Footprint in production (player chain)'
status: To Do
assignee:
  - live-agent
created_date: '2026-12-10T13:00:00Z'
updated_date: '2026-12-10T13:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-16
dependencies: []
priority: low
card: "placerwire"
branch: agent/placerwire
owns:
  - "cmd/d2bot/vaulttidy.go"
  - "cmd/d2bot/tidywire_test.go"
  - "internal/vaultkeep/keep.go"
  - "internal/vaultkeep/placewire_test.go"
exclusive: []
contracts: []
result: "wireTidy now sets Keeper.Placer/Footprint (same placer and sizes as the Tidy), so the displaced piece of an Equip and a stowed charm land on a tab, not the shelf; no new knob; tests for Sorceress and Paladin; NOT verified live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Card 1 of the placerscope note (docs/research/vault-placer-scope-2026-12-10.md, branch agent/placerscope). Tests: wiring test in cmd/d2bot; order Equip, direct Equip and Stow with the wired placer, then PlanTidy has zero moves.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 wireTidy sets Placer and Footprint (nil without an item table); wiring test passes
- [x] #2 Equip (order and direct) and Stow land positioned for Sorceress and Paladin; chain then PlanTidy has zero moves
- [ ] #3 Live drill (equip a displacing item, read the position): not done, card placerlive
<!-- AC:END -->
