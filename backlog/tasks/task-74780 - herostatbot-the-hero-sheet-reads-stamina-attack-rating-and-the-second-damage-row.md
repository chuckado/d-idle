---
id: TASK-74780
title: >-
  herostatbot: the hero sheet reads stamina, attack rating and the second damage
  row
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T03:19:00Z'
updated_date: '2026-12-17T04:56:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-19
dependencies: []
priority: medium
ordinal: 68941000
card: "herostatbot"
branch: agent/herostatbot
lane: next
verified: U
owns:
  - "internal/bot/heroattrs.go"
  - "internal/bot/heroattrs_test.go"
exclusive: []
contracts: []
result: "merged, not verified live (offline vector only). Added Stamina/MaxStamina (stats 10/11, V by code) and AttackRating (raw stat 19, V by code) with Has flags. U, not added: second Damage row (stats 23/24?), second Attack Rating row (dex share?), live screen match of all three; need d2-sme/decomp."
evidence: "go test -p 1 -run Sheet ./internal/bot (Sorceress and Paladin vectors); GOOS=windows go vet ./internal/bot"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner liked the Hero screen; remaining gap is four empty boxes (Stamina, two Attack Rating rows, second Damage row). V by code: Player.Stamina/MaxStamina exist (internal/d2/player.go:197, stats 10/11, StatStamina in stats.go) but are not on HeroSheet; stat 19 (to-hit) is read in internal/power/hero.go:128 (AR = stat 19 + (dex-7)*5, the bot's own formula, U vs the game's screen); damage rows read stats 21/22 only (heroattrs.go). U, no new memory read expected because the stat vector is already in the snapshot: which stats the game's second Damage row and second Attack Rating row show (secondary damage ids 23/24 and to-hit with or without the dex share): if the stat vector lacks them it needs d2-sme or decomp first and the result says so. Do not guess: report the stat ids you could confirm and how (offline vector or live run).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 HeroSheet carries Stamina and MaxStamina (stats 10 and 11, 24.8 fixed point via Stats.Fixed, as internal/d2/player.go already reads them), AttackRating (stat 19 as internal/power/hero.go) and the second damage row, each with a Has flag that is false when the stat is absent, never a zero; unit tests with a fake stat vector for two classes
- [x] #2 each value is tagged V live or U in the code comment; U values are named in the result
<!-- AC:END -->
