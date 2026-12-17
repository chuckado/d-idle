---
id: TASK-1657
title: >-
  dlgrad1: combat.deliveryUpkeep graduates to default ON (mode 2, the upkeep
  driver acts)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T19:53:00Z'
updated_date: '2026-12-04T21:08:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 738000
card: "dlgrad1"
no_milestone: "graduation of an existing dark-launch knob"
branch: agent/dlgrad1
lane: next
verified: offline
owns:
  - "internal/env/tuning_combat.go"
  - "internal/combat/upkeep_test.go"
  - "internal/combat/fixbuff_test.go"
  - "internal/combat/necro_test.go"
  - "docs/knobs.md"
  - "data/darklaunch/combat.deliveryUpkeep.json"
exclusive: []
contracts: []
result: "combat.deliveryUpkeep now defaults to 2: the state-observed upkeep driver acts for every class (ships ON, owner approval 2026-12-04); 0 (old pass) and 1 (shadow) stay as rollback modes; [dark-launch] removed, ledger row default-on. Verified offline (unit tests, Paladin and Sorceress); not verified live."
evidence: "data/darklaunch/combat.deliveryUpkeep.json note: live on sandbox Doofer at mode 2 since 2026-11-27, 45 min flip window closed clean (no hard breach); offline combat.buffs-stay-up (TestBuffsStayUp, Sorceress and Barbarian) and TestUpkeepOnByDefaultAndOffPath (Paladin and Sorceress). docs/probes/lab-night-results-2026-11-28.md listed the scenario run as not run; the owner approved graduation anyway."
controls: "knob combat.deliveryUpkeep (0 old pass, 1 shadow, 2 driver) via tuning overrides; rollback = set 0"
knob:
  - "combat.deliveryUpkeep"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner approved 2026-12-04. Done when: default 2, knobs.md regenerated, row default-on, tests green.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Default of combat.deliveryUpkeep is 2, [dark-launch] removed, knobs.md regenerated, ledger row default-on
- [x] #2 Tests: Paladin and Sorceress with the driver on by default, knob-off path (0) still works
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
