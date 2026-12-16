---
id: TASK-74643
title: 'mercfieldsbot: the merc view carries name, level, life and maxLife'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T17:48:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-19
dependencies: []
priority: low
ordinal: 68878000
card: "mercfieldsbot"
branch: agent/mercfieldsbot
lane: next
verified: U
owns:
  - "internal/merc/playerrevive.go"
  - "internal/merc/playerrevive_test.go"
  - "cmd/d2bot/mercplayer.go"
  - "docs/merc-revive.md"
exclusive: []
contracts: []
updated_date: '2026-12-16 18:25'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Flutter Hero panel (uimercwords, TASK-74639) shows one merc line 'Rogue  Lv 12  Life 150/200' in the game's terms but /api/merc sends no name, level or life, so it falls back to 'Mercenary [dead]'. Source check (V, read in the repo 2026-12-16): GET /api/merc is served by internal/watch/mercapi.go from mercAPIAdapter in cmd/d2bot/mercplayer.go, which returns merc.PlayerView from w.playerInputs(); the loadout summary (internal/watch/loadoutsummary.go) already has merc Name, Type and Level from the hero status, so the values exist in bot code, which is why this is a bot-lane card. Life is the open part: check whether playerInputs or the hero status carries merc life; if not, say so and omit life and maxLife (U) rather than invent. Chain, bottom-up: this card (bot), then mercfieldsapi (pins the shape), then mercfieldsui (the app reads them). Contract: docs/contracts/merc-policy.md names the revive numbers; check if the new fields need a line there.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 merc.PlayerView (GET /api/merc, schema watch.merc/1) gains the additive fields name, level, life and maxLife, filled from the hero and merc reading that playerInputs() already has (the same source as the loadout line 'Mercenary: Rogue Scout, level 9, dead'); absent or unread values are omitted (omitempty), the existing fields do not change
- [ ] #2 Unit test with a fake reading for alive, dead and none; two classes of merc (Rogue and Desert Mercenary or Iron Wolf) so the name is not hard-coded
- [ ] #3 docs/merc-revive.md lists the new fields
<!-- AC:END -->
