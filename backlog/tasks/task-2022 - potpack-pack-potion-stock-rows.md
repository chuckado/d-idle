---
id: TASK-2022
title: 'potpack: class and level rows for the pack potion stock (healing and mana)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 2022000
card: "potpack"
branch: agent/potpack
lane: later
evidence: "reference docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md; go test -p 1 ./internal/env ./internal/loot (TestPackStock: Sorceress and Paladin at three levels, unknown class, knob 0)"
verified: U
owns:
  - "internal/env/tuning_loot.go"
  - "docs/probes/potpack-2026-12.md"
  - "internal/loot/loot.go"
  - "internal/loot/potionplan.go"
  - "internal/env/packstock_test.go"
  - "internal/loot/lootskip_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-17 05:03'
partial: true
partial_reason: "AC2 is a lab run (staged tier run, mana trips counted); plan stage 4 kit sizing (internal/town/planshadow.go) still uses the scalar knobs"
result: "merged, not verified live. Class/level rows (pal, sor; default row 4/2) in env.PackStockRows, read by Looter.potionBuffer. Owns widened, approved by the coordinator 2026-12-16 (internal/loot/loot.go, potionplan.go, internal/env/packstock_test.go). Owns widened again for internal/loot/lootskip_test.go (gate fix: two old pack-buffer tests pinned 4/2 and fail with the real class tables), approved by the coordinator 2026-12-16."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay carries 4 to 8 healing and 4 to 10 mana potions in the pack at level 1 to 12 (BuildFiles/*/*StartBuild.js); ours is 4 and 2 for every class. Done when: per class and level stock rows exist as data and a staged run shows the effect on mana trips and on the Paladin heal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rows as data, not a formula in Go; table test for two builds at three levels
- [ ] #2 staged tier run before and after, mana trips counted; pack cell budget checked against loot.freeCellsKeep
<!-- AC:END -->
