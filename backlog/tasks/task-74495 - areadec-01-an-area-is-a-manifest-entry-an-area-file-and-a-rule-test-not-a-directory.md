---
id: TASK-74495
title: 'areadec-01: an area is a manifest entry, an area file and a rule test, not a directory'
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
ordinal: 68795000
card: "areadec-01"
branch: agent/areamap
lane: next
verified: offline
result: "DECIDED by the areas agent 2026-12-14 (free-rein order of the owner; the owner can overturn it). An area is lines in tools/areas/areas.tsv, an instruction file lanes/<lane>/<name>/CLAUDE.md, a test command and, once closed, import rules with a shrinking allow list. No package moves into an area directory. Reason: the manifest gives the reading scope and the rules without touching an import line, while a move rewrites imports in 75 (vault) to 197 (combat) files and breaks the build of every active branch that adds a file in a moved directory. No docs/decisions.md line was written (agents may not edit that file): the coordinator files it if the owner keeps the decision."
evidence: "areagraph.py movecost: vault 75 files outside and 56 inside change an import, 3 of 44 active branches hit; quests 169 files, 9 branches, 6 added files; combat 197 files, 7 branches, 7 added files. internal/ nesting would protect 0 of the 10 vault packages (all are imported by cmd/d2bot or internal/watch)."
owns:
  - "docs/research/areas-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 01 of the areas plan, made by the areas agent on 2026-12-14 under the owner's free-rein order (the owner can overturn it; it is listed in the report). Question: how is the code base chunked below the lanes? Decision: virtual areas. An area is lines in tools/areas/areas.tsv, an instruction file lanes/<lane>/<name>/CLAUDE.md, a test command and, once closed, import rules with a shrinking allow list. No package is moved into an area directory now. Evidence and what would change it: docs/research/areas-proposal-2026-12-14.md sections 4 and 5. Done when: the box holds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The decision, its reason and its evidence are in result: and evidence:, and section 9 of docs/research/areas-proposal-2026-12-14.md says the same
<!-- AC:END -->
