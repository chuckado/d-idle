---
id: TASK-51800
title: 'mercplayer: merc is the player''s until the Andariel kill (claim order, auto_merc unlock, purse guard)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-11T02:30:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 51800000
card: "mercplayer"
no_milestone: "held 0.1.9 work, config-hash-changing"
branch: agent/w-mercplayer
lane: next
ship: on
result: "Cards 1, 5, 6 and the claim row of docs/research/merc-player-managed-spec-2026-12-10.md. Offline only (not verified live). merc.auto 0 in the app preset: no claim, hire, rehire, revive or gold-farm detour by the bot; the free Rogue is the players order (needs row merc:claim, POST /api/merc/claim); auto_merc unlock at the Andariel kill on Normal lays merc.auto 1 and merc.revivePursePct 50. Tests (Sorceress and Paladin; fail on old code at runtime): TestMercAutoOffNothingActsByItself (revived by itself with merc.auto 0), TestMercAutoOffNoHireByItself (hired by itself), TestAutoReviveStaysWithinThePurseShare (750 of 1000 gold is over half the purse: merc revived). App config hash bd1ab4ff086a to 26cb66757375. Skipped (need the hire window reader or later cards): merc:dead and merc:hire rows, player Hire route, tapper, buy-best hire."
evidence: "needs row merc:claim on /api/glance"
verified: U
owns:
  - "internal/bot/"
  - "internal/merc/"
  - "internal/task/"
  - "internal/automation/"
  - "internal/quest/baaldone.go"
  - "internal/apppreset/"
  - "internal/effcfg/effcfg_test.go"
  - "internal/env/tuning_merc.go"
  - "internal/watch/mercapi.go"
  - "cmd/d2bot/"
  - "data/unlocks/automations.json"
  - "release/features.json"
  - "tools/provingground/scenarios/apppreset.json"
  - "tools/provingground/golden/"
  - "docs/automation-unlocks.md"
  - "docs/merc-wire.md"
  - "docs/merc-revive.md"
  - "docs/knobs.md"
  - "internal/questboard/"
  - "internal/env/tuning_quests.go"
  - "cmd/d2bot/questwire.go"
  - "docs/questboard.md"
  - "backlog/tasks/task-50901 - bosscap-cap-boss-purse-and-merc-revive-gold-on-a-failing-optional-quest.md"
exclusive: []
contracts: []
knob:
  - "merc.auto"
  - "merc.revivePursePct"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner 2026-12-10, the mercenary is the player's until the Andariel kill. Done when: the bot stops managing him before the unlock, the free Rogue is a player order with a needs row, the unlock record auto_merc exists, and the automatic revive keeps to a share of the purse.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 merc.auto 0 stops claim, hire, rehire, revive and gold-farm detour of the bot; the player's Revive order still works (Sorceress, Paladin)
- [x] #2 Free Rogue claim is a player order with a merc:claim needs row and POST /api/merc/claim
- [x] #3 auto_merc unlock at the Andariel kill on Normal lays merc.auto 1 and merc.revivePursePct 50; validator takes andariel
- [x] #4 Automatic revive stays within merc.revivePursePct of the gold held
<!-- AC:END -->
