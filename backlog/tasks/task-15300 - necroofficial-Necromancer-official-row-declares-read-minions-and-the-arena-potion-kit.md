---
id: TASK-15300
title: 'necroofficial: Necromancer official row declares read.minions and the arena potion kit'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T20:00:00Z'
updated_date: '2026-12-07T20:00:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-lab
dependencies: []
priority: high
ordinal: 735000
card: "necroofficial"
no_milestone: "follows necrorerun line"
branch: agent/necroofficial
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/official.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "cmd/d2scenario/official_test.go"
  - "backlog/tasks/task-15300 - necroofficial-Necromancer-official-row-declares-read-minions-and-the-arena-potion-kit.md"
evidence: "go test -p 1 ./cmd/d2scenario ./internal/scenario ok on the worker host; bot logs of seeds 9764, 9768, 9771 (job official-20261207-173333-b6cf5f7f): warning 'combat minion read failed ... debug minions needs d2d --read-combat', boss life 100 percent in every boss view, chicken at 20 percent with belt hp=0"
result: "official.necromancer-andariel-t18-town copied from the Sorceress row, which lacks needs read.minions (d2d started without --read-combat, the army census reads no minion alive) and the arena's kit_extra 4 hp1; both added from what d2scenario bossarena plan writes for the same cell, plus a test that every official row's needs follows its combat profile. NOT verified live: the rerun is the coordinator's."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Necromancer official cell read 0 of 9 where the arena cell read 10 to 11 of 12; the row differs from the arena plan by needs and kit_extra. Done when: the row matches the arena plan and a test pins the needs rule.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 official row carries needs read.minions and kit_extra hp1 x4, golden regenerated
- [x] #2 test: official rows' needs follows the combat profile (Necromancer and Sorceress)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
