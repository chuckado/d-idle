---
id: TASK-12420
title: 'necrorerun: Necromancer readiness gaps (curse memory from the table) and the Verified arena rerun row'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T21:30:00Z'
updated_date: '2026-12-07T21:30:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
milestone: m-6
dependencies: []
partial: true
partial_reason: "the Verified arena rerun needs a free Mac slot and this branch merged first; commands in the probe doc"
priority: medium
ordinal: 12420000
card: "necrorerun"
branch: agent/necrorerun
lane: next
verified: U
owns:
  - "internal/combat/necro.go"
  - "internal/combat/necro_test.go"
  - "tools/provingground/scenarios/official.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "data/seeds/heldout.d/necrorerun.json"
  - "docs/probes/necrorerun-2026-12-07.md"
evidence: "go test -p 1 ./internal/combat ./internal/scenario ./cmd/d2scenario ok at nice 19 on the worker host; d2scenario validate ok"
result: "Curse memory now follows the skills.txt duration (ln34) capped by the profile; Necromancer official row and 12 registered seeds added; gaps (a) (b) (d) found already done, (c) caps are not in skills.txt, (e) cause already in necrosolid. NOT run: the rerun (M4 slots full, M1 disk), commands in the probe doc. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Necromancer clvl 18 arena cell needs a Verified rerun on main and the offline gaps checked. Done when: gaps answered, row and seeds registered, rerun commands handed back.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Offline gaps (a) to (e) answered with evidence in docs/probes/necrorerun-2026-12-07.md
- [x] #2 Curse memory from the table, tests on Necromancer and a necro-less profile
- [x] #3 Necromancer official row and fresh seeds registered
- [ ] #4 Verified arena rerun (not started: no free Mac slot)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
