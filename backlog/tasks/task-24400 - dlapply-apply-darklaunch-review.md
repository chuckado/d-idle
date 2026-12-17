---
id: TASK-24400
title: 'dlapply: apply the dark-launch review 2026-12-08'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T15:00:00Z'
updated_date: '2026-12-08T15:00:00Z'
labels:
  - docs
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 800000
card: "dlapply"
no_milestone: "ledger hygiene"
branch: agent/dlapply
lane: next
verified: U
owns:
  - "data/darklaunch/"
  - "internal/env/tuning_loot.go"
  - "internal/loot/rulesengine.go"
  - "internal/loot/rulesengine_test.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
evidence: "tools/darklaunch/check.py ok, tools/ci/check.sh --hygiene-only ok, go test ./internal/loot ./internal/env ./tools/knobdump ok"
result: "User approval 2026-12-08 of docs/research/darklaunch-review-2026-12-08.md applied: loot.rulesEngine closed default-on (stage 1), stages 2 and 3 split into the new knob loot.rulesEngineLate (default 0, dark row, no behavior change); KEEP DARK rows dated and noted (combat.dangerScore by_design, the 3-day rule cannot hold a 14-day date); rows added for route.roadFloorsOff and campaign.denNoKitMinLevel (by_design, review 2026-12-22); respec.planSwitch and bot.monDmgPct already had rows; the other den and potion knobs of the brief are not default-off or not on main. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the user approved the one-go table of the dark-launch review. Done when: the ledger files follow it and the hygiene checks pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 loot.rulesEngine closed, stages 2 and 3 in a new default-0 knob with a row
- [x] #2 KEEP DARK rows dated and noted, no default changed
- [x] #3 Rows for the treatment levers on main that had none
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
