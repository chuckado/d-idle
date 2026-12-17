---
id: TASK-74443
title: >-
  earnedpicker: farm picker lifts the thin-kit floor for fields far below the
  hero
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T03:24:00Z'
updated_date: '2026-12-15T22:33:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 68757000
card: "earnedpicker"
no_milestone: "earned act 1 cause 2, owner decision 2026-12-14"
branch: agent/earned-picker
lane: next
ship: on
evidence: farm picker log line chose area (Black Marsh 6 or Tamoe 7, not Blood Moor 2) at clvl 14+ with under 2 potions
verified: U
owns:
  - "internal/plandata/admission.json"
  - "internal/admit/admit_test.go"
  - "internal/bot/farmmodel_test.go"
exclusive: []
result: "Not verified live. admission.json kitFloor gets a tier (0 potions, farBelow 8 from clvl 14): offline model (areaxp.csv, Sorceress rows and Paladin v3 rows) goes from 2.9 to 335-610 XP/min and 2.8 to 39-51 gold/min at clvl 14-17 with 0-1 potions; unchanged below 14. Plan data changed: config hash moves (admission.json)."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Recert drain: six Sorceress heroes at clvl 15 to 17 farmed Blood Moor (about 3 XP/min modelled) because kitFloor opens only the first field below 2 potions. Done when the offline model test passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A hero with 0 or 1 healing potions at clvl 14 or higher is no longer held in the first field: the kit floor opens fields whose monsters are 8 levels under it
- [x] #2 Offline model test (Sorceress and Paladin rows, clvl 8 to 17) shows 5x XP and 3x gold per minute at clvl 15 to 17 and no change below clvl 14
<!-- AC:END -->
