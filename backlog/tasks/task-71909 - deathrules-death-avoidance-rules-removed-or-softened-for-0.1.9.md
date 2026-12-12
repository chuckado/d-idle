---
id: TASK-71909
title: 'deathrules: death-avoidance rules removed or softened for 0.1.9'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T04:15:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 68716000
card: "deathrules"
no_milestone: "HELD 0.1.9 branch, never queued"
branch: agent/deathrules
lane: next
verified: U
owns:
  - "internal/bot"
  - "internal/env"
  - "internal/questboard"
  - "data/questboard/act1.json"
  - "data/darklaunch"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-11 (death is inevitable): remove R2 and R3, soften R1, R5, R11, drop the clvl 18 Andariel gate (R4), for the HELD 0.1.9 stack. Done when: each rule changed with a Sorceress and Paladin test, the old and new defaults are in the result, and the new effcfg hash is reported.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 R2 R3 R1 R5 R11 R4 each changed with a Sorceress and Paladin test
- [ ] #2 new defaults table and effcfg hash in result
<!-- AC:END -->
