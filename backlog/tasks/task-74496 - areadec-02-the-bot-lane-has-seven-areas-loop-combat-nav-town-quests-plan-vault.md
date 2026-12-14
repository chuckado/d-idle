---
id: TASK-74496
title: 'areadec-02: the bot lane has seven areas: loop, combat, nav, town, quests, plan, vault'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T20:24:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68796000
card: "areadec-02"
branch: agent/areamap
lane: next
verified: offline
result: "DECIDED by the areas agent 2026-12-14 (free-rein order). Seven areas in the bot lane: bot/loop, bot/combat, bot/nav, bot/town, bot/quests, bot/plan, bot/vault; every bot-lane Go package is in exactly one (test TestEveryBotPackageHasAnArea). Only vault and quests are stable communities of the import graph; the other five are working sets drawn by domain around one hub package each, and the proposal says so. Other lanes get areas only for a slice (api/vault, core/vault, lab/vault, ui/vault). The coordinator files the docs/decisions.md line if the owner keeps it."
evidence: "areagraph.py cluster: 9 communities, modularity 0.542, 72 of 88 packages in a community whose majority area is their own; with no hub removed 70 of 93, with fan-in 8 or more removed 70 of 81; the vault and quests communities are identical in all three."
owns:
  - "docs/research/areas-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 02 of the areas plan (areas agent, 2026-12-14, free-rein order). Question: which areas? Decision: seven areas in the bot lane (bot/loop, bot/combat, bot/nav, bot/town, bot/quests, bot/plan, bot/vault), chosen from deterministic Louvain clustering of the symbol-reference graph and then named by domain; every bot-lane package is in exactly one (test TestEveryBotPackageHasAnArea). Only vault and quests are stable communities under every clustering setting; the other five are working sets drawn by domain around one hub package each. The api, core, lab and ship lanes get areas only where a slice needs them (api/vault, core/vault, lab/vault, ui/vault). Evidence: proposal section 3. Done when: the box holds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The decision, its reason and its evidence are in result: and evidence:, and section 9 of docs/research/areas-proposal-2026-12-14.md says the same
<!-- AC:END -->
