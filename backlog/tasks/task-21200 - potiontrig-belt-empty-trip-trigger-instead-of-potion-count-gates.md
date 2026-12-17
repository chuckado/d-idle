---
id: TASK-21200
title: 'potiontrig: opt-in belt-empty trip trigger (town.beltTrigger) instead of the potion-count gates, plus paired earned rows'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T18:00:00Z'
updated_date: '2026-12-08T18:00:00Z'
labels:
  - bot
  - bot-fix
  - unverified-live
  - lane-bot
dependencies: []
priority: medium
ordinal: 739000
card: "potiontrig"
no_milestone: "gates synthesis item 4, user go 2026-12-08 (phase 2 of the progression-gate review)"
branch: agent/potiontrig
lane: next
verified: offline
partial: true
partial_reason: "the paired earned runs are the coordinator live check; no lab run was launched"
owns:
  - "internal/env/tuning_town.go"
  - "internal/env/belttrigger_test.go"
  - "internal/town/chores.go"
  - "internal/town/belttrigger_test.go"
  - "internal/task/route.go"
  - "internal/task/world.go"
  - "internal/task/belttrigger_test.go"
  - "internal/admit/admit.go"
  - "internal/admit/belttrigger_test.go"
  - "internal/bot/admission.go"
  - "internal/bot/kitgate.go"
  - "internal/bot/povertyfarm.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/belttrigger_test.go"
  - "docs/knobs.md"
  - "data/darklaunch/town.beltTrigger.json"
  - "data/seeds/heldout.d/earned15.json"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
result: "Knob town.beltTrigger (default 0, dark; main unchanged, existing package tests pass with it off). On: hero goes to town when the belt and pack hold no healing potion, from clvl 3, gold above 500, a portal source (SoloLeveling's numbers; SoloPlay says clvl above 2, gold above 1000); the count gates stop holding or rerouting it: town count trips, road/tower kit counts and portal charges (task.kitWhyAt), admit road kit and kit floor tiers, kit band minimums. Rows level.fresh-andariel-b-potion and level.fresh-andariel-sorc-b-potion (Earned, 6 seeds each, 2780 to 2791 in earned15.json). Not run live."
evidence: "go vet and go test of env, town, task, admit, bot; go run ./cmd/d2scenario validate; tools/preflight-local.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: potion-count gates produced a deadlock and 114 to 122 town/field loops in our lab (gates register A16, A21, A22); both prior-art sources trip on an empty belt instead. Done when: the treatment is an opt-in knob with default behaviour unchanged, and paired Earned rows exist for a Paladin and a Sorceress.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Knob town.beltTrigger default 0 with its dark-launch row; knobs.md regenerated
- [x] #2 Count gates give way to the trigger in town trips, the road/tower kit, the admission rows and the kit band
- [x] #3 Unit tests with fakes for two classes; existing package tests unchanged with the knob off
- [x] #4 Paired Earned rows -b-potion with fresh registered seeds 2780 to 2791
- [ ] #5 Paired earned runs judged (live check, not done here)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
