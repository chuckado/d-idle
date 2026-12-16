---
id: TASK-74604
title: 'gatekitwait: change behaviour at the clvl 18 gate wall instead of waiting 2000 game minutes'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T15:27:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 68858000
card: "gatekitwait"
branch: agent/gatekitwait
lane: next
verified: U
owns:
  - "internal/bot/actgate.go"
  - "internal/plandata/actgates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Source: docs/probes/earned-andariel-treatment-2026-12-16.md (ranked proposals; all U until tried). Proposal 5: seed 6100 sat at clvl 18 with gate_potions 6 and gold 0 and went VOID (2.7 wall hours). The owner kept the Act 1 gate definition: change the behaviour at the wall, not the gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 after N game minutes at the gate with gold 0 the bot farms gold in a safe field or lowers the potion floor, N in data
- [ ] #2 test on two builds; result says merged, not verified live unless an earned run exists
<!-- AC:END -->
