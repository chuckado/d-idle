---
id: TASK-56901
title: 'w-mercprice: hire gates use the real hire price by act and level'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T07:02:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 51801000
card: "w-mercprice"
no_milestone: "follow-up to the held 0.1.9 merc stack"
branch: agent/land019-p3
lane: next
verified: U
evidence: "merged via queue #3155 (commit 8d131ac, 2026-12-13); not verified live"
owns:
  - "internal/plandata/hireprice.go"
  - "internal/plandata/hireprice.json"
  - "internal/plandata/hireprice_test.go"
  - "internal/task/world.go"
  - "internal/task/act2.go"
  - "internal/task/act3.go"
  - "internal/task/act5.go"
  - "internal/task/hiregold_test.go"
  - "internal/env/tuning_route.go"
  - "internal/env/tuning_bot.go"
  - "internal/bot/resource.go"
  - "internal/bot/merchiregate_test.go"
  - "cmd/d2bot/mercwire.go"
  - "cmd/d2bot/mercwire_test.go"
  - "cmd/d2bot/mercauto_test.go"
  - "internal/town/merc.go"
  - "internal/merc/logs.go"
  - "internal/merc/logs_test.go"
  - "docs/merc.md"
  - "docs/sme/mercenary.md"
  - "docs/sme/economy-data.md"
  - "docs/sme/blood-raven-caster.md"
  - "docs/survival/ledger.md"
exclusive: []
contracts: []
result: "Not verified live (offline tests). Gates: plandata.HirePriceRange (hireprice.json, V per docs/research/merc-hire-price-correction-2026-12-11.md); campaign.hireGoldAct2/3/5 default 0 = derived; bot.mercHireMinGold 400 stays a floor. Runtime red on the base (83affcd9c): TestHireStepReadyAtRealPrice: 'act2 clvl10 gold 400 affords the 350 Desert row: Ready fault resource: not enough gold to hire', 'act3 clvl20 gold 1600 is short of the 2400 Iron Wolf row: Ready fault <nil>, want ready=false', 'act5 clvl20 gold 9500 affords the 9000 Barbarian: Ready fault resource: not enough gold'. Config hash (env -u D2BOT_RUN go run ./cmd/effcfg --app): base a3b80fa2ba20, new 2e723982ade9 (knob defaults changed); gates.json untouched. Left: contracts/merc-policy.md:159 and the docs/town.md, items.md, two research-doc 360 lines (agent/mercprice)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hire gates use the real Normal price by act, difficulty and clvl
- [x] #2 Wrong 360 constants, comments, test data and doc lines fixed
<!-- AC:END -->
