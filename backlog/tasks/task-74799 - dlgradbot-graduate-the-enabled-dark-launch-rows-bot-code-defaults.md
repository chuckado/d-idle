---
id: TASK-74799
title: 'dlgradbot: graduate the enabled dark-launch rows (bot code defaults)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-17T05:43:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-74794
priority: medium
ordinal: 68947000
card: "dlgradbot"
no_milestone: "dark-launch ledger fix (owner decision 2026-12-16)"
branch: agent/dlgradbot
lane: next
ship: on
evidence: go test -p 1 ./internal/env ./internal/apppreset; python3 -I tools/darklaunch/check.py ok; scenario or soak line per row named in the result
verified: U
owns:
  - "internal/env/tuning_bot.go"
  - "internal/env/tuning_combat.go"
  - "internal/env/tuning_items.go"
  - "internal/env/tuning_quests.go"
  - "docs/knobs.md"
  - "data/darklaunch/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-16 part 3: graduate the 8 enabled rows. Defaults live in internal/env/tuning_*.go (bot lane). items.advisor is also set in internal/apppreset/apppreset.go (ship lane): see card dlgradship. Done when merged and the rows read default-on or by_design.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 per row, either the code default is the new behaviour and the row is status default-on, or the row stays with a reason and becomes by_design: bot.arbiterControl, bot.arbiterFamilies, bot.checkpointEnable, combat.missileDodge, combat.standOK, items.advisor, quests.stepExec, town.plan (8 rows; listed with 'report.py'/data/darklaunch status enabled)
- [ ] #2 docs/knobs.md regenerated; env tests for the changed defaults pass against two builds where the knob is build-specific; none of this merges before the 12-17 night drain data is read (coordinator releases it)
- [ ] #3 tools/preflight-local.sh clean
<!-- AC:END -->
