---
id: TASK-22300
title: 'denpair: opt-in Den of Evil gate treatments (SoloLeveling clvl 1, SoloPlay clvl 8) and paired earned rows'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T19:00:00Z'
updated_date: '2026-12-08T19:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 735700
card: "denpair"
no_milestone: "user go 2026-12-08: phase 2 of the progression-gate review, A19/B39"
branch: agent/denpair
lane: next
verified: U
owns:
  - "internal/env/tuning_route.go"
  - "internal/task/campaign.go"
  - "internal/task/world.go"
  - "internal/task/denpair_test.go"
  - "internal/bot/task.go"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/denpair.json"
evidence: "offline: d2scenario validate (366 scenarios), go test internal/task, labrun go test internal/env internal/bot cmd/d2scenario; no run launched"
result: "Finding: the class knobs campaign.denMinLevelMelee/Caster (range 1..12) alone cannot open the Den at clvl 1, because the Den entry also carries a hardcoded kit-less floor of 5 (NoKitMinLevel, internal/task/campaign.go) that every fresh hero hits (no portal, under 3 potions). New knob campaign.denNoKitMinLevel (default 5 = old constant, zero-diff, test) replaces it. Treatment A (SoloLeveling, Den first at clvl 1) = denMinLevelMelee 1, denMinLevelCaster 1, denNoKitMinLevel 1 on rows level.fresh-andariel-b-den1 (seeds 2940-2945) and -sorc-b-den1 (2946-2951). Treatment B (SoloPlay) only partly expressible: level.fresh-andariel-b-den8 (2952-2957) and -sorc-b-den8 (2958-2963) set the class floors to 8; the 1000 gold test, the skip window 9-11 (Sorceress 9-17) and Cave/Bishibosh before the Den are rules we lack. expect_label Earned, seeds in data/seeds/heldout.d/denpair.json. Not run: no lab run launched, nothing verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: gates synthesis A19/B39, the widest prior-art split (SoloLeveling Den at clvl 1, SoloPlay clvl 8 plus 1000 gold, ours 3/5 plus a kit-less 5). Done when: both treatments are opt-in, defaults are zero-diff, and paired earned rows with registered seeds exist. Risk: a clvl 1 caster dies in the Den (D2DPACE, 4 potions in 12 s); the proof metric is deaths and game minutes to Andariel. Their gate presumes rules we lack: SoloLeveling's start kit flow (potions and scrolls restocked every chore pass, leave the Den at once when Corpsefire cannot be hurt), SoloPlay's gold gate and Cave/Bishibosh first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 New knob campaign.denNoKitMinLevel defaults to the old constant 5; unset World value keeps it (test, two class floors)
- [x] #2 Paired -den1 and -den8 earned rows for Paladin and Sorceress with 6 registered seeds each from 2940; tiers and setup golden updated
- [ ] #3 Live: run the arms and compare deaths and time to Andariel (not done, no lab run)
<!-- AC:END -->
