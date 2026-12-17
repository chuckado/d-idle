---
id: TASK-74796
title: >-
  herostatar: the hero sheet's Attack Rating as derived (stat 19 + dex share,
  then the percent bonus stat 119), tagged U against the screen
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T04:44:00Z'
updated_date: '2026-12-17T06:21:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-19
dependencies: []
priority: low
ordinal: 68946000
card: "herostatar"
branch: agent/herostatar
lane: next
verified: U
owns:
  - "internal/bot/heroattrs.go"
  - "internal/bot/heroattrs_test.go"
  - "internal/bot/catalog.go"
  - "cmd/d2bot/wiring_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. Owns widened, approved by the coordinator 2026-12-16 (catalog.go: ToHitFactor forward on dataCatalog). The Hero screen's Attack Rating may differ from the game's C screen until the lab comparison (lab-live-boxes list): Hero screen AR vs HeroSheet.AttackRating for a Paladin and a Sorceress with a dex or to-hit% item. Order dex share then percent, dex-7 base and stat 19 content are U. Owns widened again for cmd/d2bot/wiring_test.go (one prodTypes Catalog row; gate #3528), approved by the coordinator 2026-12-17."
evidence: "go test -run TestSheet ./internal/bot; go vet; GOOS=windows go vet ./internal/bot"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
d2-sme answer 2026-12-16 (S, files read: charboxes probe doc, heroattrs.go, power/hero.go; no live check): the sheet's Attack Rating = stat 19 + dex share ((dex-7)*5, per-class factor in charstats, U) and then the percent bonus stat 119 item_tohit_percent applies; our power formula leaves the percent out. Follows herostatbot (74780, merged). Display only, not a play change; the bot's own power formula in internal/power/hero.go stays untouched.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 HeroSheet.AttackRating becomes derived: stat 19 plus the dex share ((dex-7)*5 with the per-class factor read from charstats, never a literal in Go), then times (100 + stat 119 percent) / 100; Has flag false when stat 19 is absent; every part tagged V or U in the code comment; two-class unit tests with a fake stat vector (Sorceress and Paladin, different dex factor); an unknown class errors naming it
- [x] #2 result says merged, not verified live and names the one live comparison for the lab list: the Hero screen's Attack Rating vs HeroSheet.AttackRating for a Paladin and a Sorceress with a dex or to-hit% item; second Damage/AR rows stay out (no off-hand for staff or sword+shield, d2-sme S)
<!-- AC:END -->
