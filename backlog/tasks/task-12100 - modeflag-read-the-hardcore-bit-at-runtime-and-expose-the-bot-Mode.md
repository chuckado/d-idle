---
id: TASK-12100
title: 'modeflag: read the hardcore bit at runtime and expose the bot Mode'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T22:00:00Z'
updated_date: '2026-12-07T22:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 735200
card: "modeflag"
no_milestone: "ADR 0035 chain, card 1 of 2 approved 2026-12-07"
branch: agent/modeflag
lane: next
verified: U
owns:
  - "internal/bot/mode.go"
  - "internal/bot/mode_test.go"
  - "internal/bot/loop.go"
  - "internal/bot/runner.go"
  - "internal/d2/player.go"
  - "internal/d2dsrc/player.go"
  - "internal/d2dsrc/hardcore_test.go"
evidence: "go vet and go test -p 1 ./internal/bot ./internal/d2dsrc ./internal/d2 (offline, fake dump and fake snapshot, Paladin and Sorceress, both modes)"
result: "d2.Player carries Hardcore and HardcoreKnown, read from the d2d dump head (player section or top level). bot.Mode (softcore/hardcore), ResolveMode (game bit, Config.Hardcore stays an operator override that wins, mismatch flagged), Runner.Mode(), resolved once per character and logged, Config.BuildTuningFor(mode) hook (identical Tuning in both modes: no rows exist). No behaviour change; death.go and goldsweep.go still read Config.Hardcore. NOT verified live: whether the fork's dump emits the hardcore field from a real hardcore hero (it is in the dump fixtures and docs/d2d-backend.md 4.3, not read back live); the stock-d2d state-verb fallback has no bit. If the field is missing the fork verb request is: dump head player.hardcore (bool) read from the character status flag 0x04."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ADR 0035 needs the mode known once at character load. Done when: the bot has a Mode from the game's own bit with the operator override, no behaviour change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hardcore bit read from the d2d dump into d2.Player, tests with a fake dump
- [x] #2 bot.Mode resolved once per character, override and mismatch rules, tests for Paladin and Sorceress in both modes
- [x] #3 No behaviour change (BuildTuningFor identical in both modes)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
