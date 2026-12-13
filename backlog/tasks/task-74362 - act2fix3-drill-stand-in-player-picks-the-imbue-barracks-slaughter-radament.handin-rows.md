---
id: TASK-74362
title: 'act2fix3: drill stand-in player picks the imbue; barracks, slaughter, radament.handin rows'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T04:59:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 68734000
card: "act2fix3"
no_milestone: "drill harness fixes under the owner goal: all Act 2 quests working"
branch: agent/act2fix3
lane: next
verified: U
controls: TODO
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "tools/provingground/scenarios/act1more.json"
  - "tools/provingground/scenarios/questdrill.json"
  - "internal/town/choice.go"
  - "internal/town/choice_test.go"
  - "internal/bot/goal.go"
  - "tools/provingground/golden/setup-banked.tsv"
  - "internal/bot/questboard_goal_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools.malus: tapper makes the item-choice tap (test red then green)
- [ ] #2 radament.handin, andariel.slaughter, tools.barracks rows corrected and rerun
- [ ] #3 shaft seed 7 run
<!-- AC:END -->
