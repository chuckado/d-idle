---
id: TASK-23000
title: 'hardknobs: expose the Den potion and kit gates as knobs (defaults unchanged) and extend the -den1 rows'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T20:00:00Z'
updated_date: '2026-12-08T20:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 735800
card: "hardknobs"
no_milestone: "coordinator brief 2026-12-08: hardgates findings H03/H04/H05 (docs/research/gates-hardcoded-2026-12-08.md), follow-up of denpair"
branch: agent/hardknobs
lane: next
verified: U
owns:
  - "internal/env/tuning_route.go"
  - "internal/task/campaign.go"
  - "internal/task/world.go"
  - "internal/task/denpair_test.go"
  - "internal/bot/goal.go"
  - "internal/bot/task.go"
  - "internal/bot/denshuttle_test.go"
  - "tools/provingground/scenarios/levelfresh.json"
  - "data/seeds/heldout.d/denpair.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "backlog/tasks/task-22300 - denpair-opt-in-Den-of-Evil-gate-treatments-SoloLeveling-clvl-1-and-SoloPlay-clvl-8-paired-earned-rows.md"
evidence: "offline: go test internal/task internal/env; labrun go test internal/bot; knobdump regenerated docs/knobs.md; no run launched"
result: "Five knobs with today's values as defaults: campaign.kitMinPotions 3 (was kitMinPotions), campaign.denPotionEntry 2 and denPotionStay 1 (bot/goal.go), campaign.denWaiverPotions 2 (the healing >= 2 literal) and campaign.denYieldGap 1; NoKitMinLevel is denpair's campaign.denNoKitMinLevel (reused). Zero diff proven by grid tests (area x potions x level x two classes in internal/bot, level x potions x portal x two class floors in internal/task). The -den1 rows (levelfresh.json) now also set kitMinPotions 1, denPotionEntry 0, denPotionStay 0, denWaiverPotions 0, so a clvl 1 hero with no potions can enter the Den; seeds 2940-2951 stay (no run had started, no re-registration, denpair.json claim updated). Not exposed here: fullKitPotions 4, GearGateLevel 5, minPotionPrice 30, worthFloor/earlyGap (H05, H06, H08, H11). Not run, nothing verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: besides the kit-less floor 5, a clvl 1 Den entry meets a second wall (denPotionEntry 2 / denPotionStay 1, the healing >= 2 waiver, denYieldGap 1, kitMinPotions 3). Done when each is a knob at today's value and the -den1 rows use them. Risk: the treatment sends a potion-less clvl 1 hero in; deaths and game minutes to Andariel are the metric. Rules of SoloLeveling that we still lack: its start kit flow restocks potions and scrolls every chore pass and leaves the Den at once when Corpsefire cannot be hurt (S, priorart-sololeveling-gates doc); SoloPlay's gold gate and Cave/Bishibosh first. Also unexposed: fullKitPotions 4 (plan rows with kit_clvl stay closed without a full belt and portal), GearGateLevel 5, minPotionPrice 30 (no potion trip under 30 gold).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Five knobs at the current values; zero-diff grid tests for two classes
- [x] #2 docs/knobs.md regenerated; the -den1 rows carry the new overrides (seeds unchanged)
- [ ] #3 Live: run the arms (not done, no lab run)
<!-- AC:END -->
