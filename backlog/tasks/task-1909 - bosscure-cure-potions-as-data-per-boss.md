---
id: TASK-1909
title: 'bosscure: cure potions as data per boss (SoloLeveling idea)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 768000
card: "bosscure"
no_milestone: "follows sololeveling research"
branch: agent/bosscure
lane: later
verified: U
result: ""
owns:
  - "internal/plandata/bosscure.go"
  - "internal/plandata/bosscure.json"
  - "internal/plandata/bosscure_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling buys thawing for Duriel and Mephisto and antidotes for Andariel and Mephisto at the door (andariel.js lines 27-32, duriel.js line 81, mephisto.js lines 132-135). We check antidotes for Andariel (internal/bot/goal.go) and I found no thawing check (U). Done when: a data row per boss names the cure and the gate can report "thawing short". Does not edit actgates.json (not owned).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 data row per boss, loader test
- [ ] #2 gate reports a named short cure with counts for two bosses
<!-- AC:END -->
