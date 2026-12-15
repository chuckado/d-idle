---
id: TASK-74498
title: 'areadec-04: an area name is a vertical slice across lanes; the lane half still binds editing'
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
ordinal: 68798000
card: "areadec-04"
branch: agent/areamap
lane: next
verified: offline
result: "DECIDED by the areas agent 2026-12-14 (free-rein order). An area name is a slice across lanes: bot/vault, api/vault, ui/vault, core/vault, lab/vault; the manifest claims files by prefix inside shared packages. The lane half still binds editing: a bot card does not edit api/vault files. The slice name is how the cards of one feature are found and linked. The coordinator files the docs/decisions.md line if the owner keeps it."
evidence: "areagraph.py history --area bot/vault: 71 branches touched bot/vault in 30 days, 43 of them also api/vault; area.py slice vault: 162 bot, 63 api, 16 ui, 4 core, 5 lab files; test TestManifestIsWellFormed fails a line that puts a path in another lane than the lane manifest."
owns:
  - "docs/research/areas-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 04 of the areas plan (areas agent, 2026-12-14, free-rein order). Question: a vault feature touches bot packages, the wire files in internal/watch, the Flutter panel and the engine verbs; is that one area or four? Decision: one name, one area per lane: bot/vault, api/vault, ui/vault, core/vault, lab/vault. The manifest claims files by prefix inside shared packages (cmd/d2bot/vault*.go, internal/watch/vault*.go). The lane rule is unchanged: a bot card does not edit api/vault files; the slice name is how the three cards of one feature are found and linked. Evidence: 43 of 71 branches that touched bot/vault in 30 days also touched api/vault (areagraph.py history); proposal section 3.4. Done when: the box holds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The decision, its reason and its evidence are in result: and evidence:, and section 9 of docs/research/areas-proposal-2026-12-14.md says the same
<!-- AC:END -->
