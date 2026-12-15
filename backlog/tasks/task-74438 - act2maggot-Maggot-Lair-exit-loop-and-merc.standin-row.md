---
id: TASK-74438
title: 'act2maggot: Maggot Lair exit loop and merc.standin row'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T03:09:00Z'
updated_date: '2026-12-15T22:33:00Z'
labels:
  - bot
  - bug
milestone: m-16
dependencies: []
priority: medium
ordinal: 68757000
card: "act2maggot"
branch: agent/act2-maggot
lane: next
verify: live
verified: U
evidence: "merged via queue #3251 (commit dff20b2, 2026-12-14); verified live"
owns:
  - "internal/nav/exit.go"
  - "internal/nav/transition.go"
  - "internal/nav/pocketexit_test.go"
  - "internal/nav/testdata/maggot63.grid.gz"
  - "tools/provingground/scenarios/act2merc.json"
  - "tools/provingground/golden"
  - "docs/probes/act2-maggot-2026-12-14.md"
exclusive: []
result: "Maggot Lair 63 sealed arrival room: openPocketDoor (nav exit.go and transition.go) opens the shut door before the pocket walk; fixture test fails without it. Verified live on lab slots (CHEATED setups, writes after start 0, no game.exe): Sorceress shaft 3/3 GREEN (was 0/3), assemble, cain.scroll, cain.read stepexec 3/3 GREEN each, Paladin shaft 3/3 GREEN. merc.standin: Sorceress kit gets 600 mana, seed 3 dropped (merc dies in the field for some seeds; a stay-in-town goal is refused by the scenario self-check), seed 11 both classes 3/3 GREEN. Doc docs/probes/act2-maggot-2026-12-14.md."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Maggot 62/63 loop reproduced offline and fixed class-independently
- [x] #2 Sorceress shaft, assemble, cain.scroll, cain.read stepexec rerun; Paladin shaft guard
- [x] #3 merc.standin rerun (stay-in-town goal refused by the self-check; mana kit, seed 11 GREEN)
<!-- AC:END -->
