---
id: TASK-23901
title: 'planrespecgold: paid plan-switch respec wired to the fork verb debug respecgold'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-08T20:51:00Z'
labels:
  - bot
  - feature
milestone: m-19
dependencies: []
priority: medium
ordinal: 18212000
card: "planrespecgold"
branch: agent/planrespecgold
lane: next
ship: dark
verified: offline
result: "Paid plan switch wired to the fork verb debug respecgold (private fork branch didle/respec-gold-20261208, commit bd4dcbf6f): the bot pays the stash (paygold) then resets without the free token; GoldReady is true only when caps list vault.paygold and hero.respecgold. Knob respec.planSwitch stays default 0. Fakes only (free spent + gold ok on two classes, gold short, no verb = plain refusal); not run live, no lab run."
owns:
  - "internal/d2dctl/respecgold.go"
  - "internal/d2dctl/respecgold_test.go"
  - "cmd/d2bot/respecd2d.go"
  - "cmd/d2bot/switchwire.go"
  - "cmd/d2bot/switchwire_test.go"
  - "internal/bot/respec.go"
  - "internal/bot/respecswitch_test.go"
  - "docs/respec-driver.md"
  - "internal/points/autoalloc.go"
  - "internal/points/desk.go"
  - "internal/points/respecstate.go"
  - "internal/points/road.go"
  - "internal/points/switch.go"
  - "internal/points/switch_test.go"
  - "internal/watch/funwire.go"
  - "internal/watch/pointsapi.go"
  - "internal/watch/pointsswitch_test.go"
  - "internal/watch/web/points.js"
  - "tools/uishots/fixtures_builds.go"
  - "tools/uishots/plancheck.py"
  - "cmd/d2bot/respecwire.go"
  - "data/darklaunch/respec.planSwitch.json"
  - "docs/knobs.md"
  - "internal/bot/respec_test.go"
  - "internal/env/tuning_respec.go"
  - "backlog/tasks/task-23501 - planrespecgo-player-plan-switch-uses-the-free-respec-first-then-gold.md"
exclusive: []
contracts: []
knob:
  - "respec.planSwitch"
partial: true
partial_reason: "AC3 needs a live drill with the knob respec.planSwitch on (ship: dark, default 0) on the private fork build with the verb debug respecgold; not run"
evidence: "Code: internal/d2dctl/respecgold.go, cmd/d2bot/respecd2d.go, cmd/d2bot/switchwire.go, internal/bot/respec.go; knob row data/darklaunch/respec.planSwitch.json. Tests internal/bot/respecswitch_test.go TestSwitchGoldPaysOnceAndLeavesTheToken and TestSwitchGoldNotWiredPaysNothing: go test -p 1 -count=1 -run TestSwitchGold ./internal/bot passes (ok). Offline fakes only."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Payer and GoldVerb wired: free spent and gold ok pays once then resets (two classes)
- [x] #2 GoldReady true only when caps list vault.paygold and hero.respecgold; otherwise plain refusal and nothing paid
- [ ] #3 Live drill (a later card)
<!-- AC:END -->
