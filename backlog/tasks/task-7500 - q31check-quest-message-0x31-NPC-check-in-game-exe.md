---
id: TASK-7500
title: 'q31check: does game.exe check the NPC for the 0x31 quest message'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-07T15:00:00Z'
updated_date: '2026-12-07T15:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 750000
card: "q31check"
no_milestone: "follows questverbs design"
branch: agent/q31check
lane: next
verified: U
owns:
  - "docs/research/quest-msg-0x31-npc-check-2026-12-07.md"
evidence: "disassembly read of game.exe 0054d750, 0054ba90, 005443b0, 005438e0 and a sample of the 35 quest handlers; d2d commands.cpp read-only. No emulator run."
result: "game.exe 0x31 path has no interaction, dialog or distance check; it trusts the client like d2d (V read, not V run). No deviation, no PR candidate. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the quest verbs design (E4/R1) did not know whether game.exe checks the NPC for 0x31. Done when: trace doc with addresses and verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with the verdict and addresses
- [x] #2 no fork fix needed, no PR candidate stated
<!-- AC:END -->
