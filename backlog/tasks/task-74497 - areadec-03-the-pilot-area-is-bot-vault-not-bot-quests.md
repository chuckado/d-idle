---
id: TASK-74497
title: 'areadec-03: the pilot area is bot/vault, not bot/quests'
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
ordinal: 68797000
card: "areadec-03"
branch: agent/areamap
lane: next
verified: offline
result: "DECIDED by the areas agent 2026-12-14 (free-rein order). The pilot area is bot/vault. Reason: it compiles against 17 packages outside itself (15 core, 2 leaf type packages) where bot/quests compiles against 61; 2 outbound and 6 inbound library edges to other bot areas where the run loop reaches into quests through 2,032 references; its own tests take 12 s. The coordinator files the docs/decisions.md line if the owner keeps it."
evidence: "areagraph.py scope bot/vault bot/quests; areagraph.py map (bot/quests used by bot/loop: 2,032 references); go test ./tools/areas lists the 8 vault edges; areagraph.py movecost (vault 3 of 44 active branches, quests 9)."
owns:
  - "docs/research/areas-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 03 of the areas plan (areas agent, 2026-12-14, free-rein order). Question: which area is chunked first? Decision: bot/vault. It compiles against 17 packages outside itself (15 core, 2 small type packages) where bot/quests compiles against 61; it has 2 outbound and 6 inbound edges to other bot areas where quests is used by the run loop through 2,011 references; a dry run of touching it hits 3 of 44 active branches where quests hits 9. Evidence: proposal sections 3 and 6. Done when: the box holds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The decision, its reason and its evidence are in result: and evidence:, and section 9 of docs/research/areas-proposal-2026-12-14.md says the same
<!-- AC:END -->
