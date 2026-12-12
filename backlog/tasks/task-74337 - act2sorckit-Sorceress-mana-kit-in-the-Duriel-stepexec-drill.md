---
id: TASK-74337
title: 'act2sorckit: Sorceress mana kit in the Duriel stepexec drill'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T20:02:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 68727000
card: "act2sorckit"
no_milestone: "drill data fix"
branch: agent/act2fix
lane: next
verified: U
controls: TODO
owns:
  - "tools/provingground/scenarios/stepexec-act2.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
result: "Verified in the lab (engine d2d rebase-20261208-e1c33aac, seed 11, repeat 3, CHEATED setup, writes after start 0): with mana stats 8/9 and 2 belt mana potions the Sorceress kills Duriel 3 of 3 (record 14 = 0x0024, was 0x0004, run 20261212-163859); the drill is still RED only at the Tyrael talk (engine: Tyrael door object 153 is never opened after Duriel dies, fork/decomp list). Data only."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Run 20261212-135600: Sorceress hero at 2/46 mana, no belt mana potions, Duriel never killed. Setup only, logged SETUP.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sorceress duriel.stepexec rerun with mana stats and belt mana potions judged
<!-- AC:END -->
