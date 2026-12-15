---
id: TASK-74499
title: 'areadec-05: the big packages are not split into sub-packages now; file groups inside them are claimed by prefix'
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
ordinal: 68799000
card: "areadec-05"
branch: agent/areamap
lane: next
verified: offline
result: "DECIDED by the areas agent 2026-12-14 (free-rein order). The big packages are not split into sub-packages now. Areas claim file groups inside them by prefix. Two later candidates with a nearly one-way cut are named: the vault files of internal/watch (9 files, 2,722 lines, used by the rest 8 times) and the per-area wire files of cmd/d2bot (51 of 114 files outside the cycle). Splitting internal/bot, combat, town or nav needs a redesign of Runner, Fighter, Town or Navigator first. The coordinator files the docs/decisions.md line if the owner keeps it."
evidence: "areagraph.py cuts: internal/bot 112 of 130 files (94 % of lines) in one cycle, Runner referenced 2,091 times from other files, 65 % of references cross the best grouping; internal/combat 96 %, Fighter 1,106; internal/watch 92 %; internal/town 85 %, Town 1,048; internal/nav 87 %; cmd/d2bot 65 %."
owns:
  - "docs/research/areas-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 05 of the areas plan (areas agent, 2026-12-14, free-rein order). Question: should internal/bot, internal/watch, internal/combat, internal/town, internal/nav be split into sub-packages? Decision: not now. In each of them 85 to 96 percent of the lines sit in one cycle of files that reference each other, held together by one type (Runner 2,091 references from other files, Fighter 1,106, Town 1,048, Navigator 513, Hub 262); 32 to 68 percent of the references cross the best file grouping found. A Go sub-package needs a one-way cut. What is done instead: file prefixes inside the big packages are claimed by areas in the manifest, as cmd/d2bot/*wire.go already does by convention. First real extraction candidates, each its own later card with its own numbers: the vault files of internal/watch (9 files, 2,722 lines, used by the rest of the package 8 times) and the per-area wire files of cmd/d2bot (51 of 114 files are outside the cycle). Evidence: areagraph.py cuts; proposal section 5. Done when: the box holds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The decision, its reason and its evidence are in result: and evidence:, and section 9 of docs/research/areas-proposal-2026-12-14.md says the same
<!-- AC:END -->
