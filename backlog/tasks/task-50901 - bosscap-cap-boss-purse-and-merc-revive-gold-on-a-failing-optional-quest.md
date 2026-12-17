---
id: TASK-50901
title: 'bosscap: cap boss purse and merc revive gold on a failing optional quest'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T01:42:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 50301000
card: "bosscap"
no_milestone: "held 0.1.9 fix"
branch: agent/w-bosscap
lane: next
ship: on
result: "After quests.spendCapFails (12) failed slices on an optional quest the bot draws no boss purse and no automatic merc revive while it is live, and the board stops retrying it; lifts at +2 levels or Try again. Offline only (not verified live). Tests: TestBossPurseStopsAfterRepeatedFailuresOnAnOptionalQuest (fails on old code: purse 3000 after 12 failed slices, Paladin and Sorceress), questboard TestSpendCap*, merc TestReviveStopsAtTheSpendCap. App config hash bfaf8094fdc6 to bd1ab4ff086a."
evidence: "log line: quest board: gave up spending gold on <quest>"
verified: U
owns:
  - "internal/questboard/"
  - "internal/bot/"
  - "internal/merc/"
  - "internal/env/tuning_quests.go"
  - "cmd/d2bot/mercwire.go"
  - "cmd/d2bot/questwire.go"
  - "docs/questboard.md"
  - "docs/knobs.md"
exclusive: []
contracts: []
knob:
  - "quests.spendCapFails"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Failed slices on an optional quest cap boss purse and merc revive gold (Paladin, Sorceress)
- [x] #2 Knobs quests.spendCapFails and quests.spendCapLevels, docs and knobs.md
<!-- AC:END -->
