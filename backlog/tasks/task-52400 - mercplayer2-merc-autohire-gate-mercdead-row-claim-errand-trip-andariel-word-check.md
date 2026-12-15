---
id: TASK-52400
title: >-
  mercplayer2: merc.autoHire gate, merc:dead row, claim errand trip, Andariel
  word check
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T02:30:00Z'
updated_date: '2026-12-12T18:02:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 51800000
card: "mercplayer"
no_milestone: "held 0.1.9 work, config-hash-changing"
branch: agent/w-mercplayer2
lane: next
ship: on
result: "Follow-up of mercplayer. merc.autoHire (default 0, hash a3b80fa2ba20, was 26cb66757375) gates the Act 2/3/5 hire steps, the legacy hire chore, HireStep and rehire; revive and claim stay on merc.auto; nothing lays autoHire yet (Duriel unlock is a later card). Needs row merc:dead (Revive verb, POST /api/merc/revive); no merc:hire row (no hire route to act on). The claim order is a town errand (errandTripStep, Town.ToTown) then rogueClaimStep. Andariel word: unlock predicate Done or reward-pending equals the Act 2 hop (Stage Cleared or Done). Offline only, not verified live. Red at runtime on 5d5f585cd (knob stubbed to compile): TestMercAutoOffNoHireByItself 'Sorceress: hired by itself with merc.auto 1 and merc.autoHire 0'; TestMercAutoHireGatesRehireNotRevive 'Sorceress: rehired by itself with merc.autoHire 0'; TestDeadRow 'row {ID: ...}' (stub returns no row); TestMercClaimOrderTakesTheHeroHomeLikeAnErrand 'the order did not take the hero home (0)'; TestLegacyHireChoreFollowsAutoHire 'Sorceress: hire wanted with merc.autoHire 0: hire'."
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
  - "docs/watch-api.md"
  - "internal/watch/testdata/routes.tsv"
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
  - "merc.autoHire"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: follow-up of TASK-51800; owner 2026-12-10, the mercenary is the player's until the Andariel kill. Done when: the bot stops managing him before the unlock, the free Rogue is a player order with a needs row, the unlock record auto_merc exists, and the automatic revive keeps to a share of the purse.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 merc.autoHire (default 0) gates hire and rehire, merc.auto gates revive (Sorceress, Paladin)
- [x] #2 merc:dead needs row posts the Revive route; no hire row without a hire route
- [x] #3 the claim order takes the hero home as a town errand
- [x] #4 the Andariel unlock predicate matches the Act 2 hop (Done or reward pending)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
