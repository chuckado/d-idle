---
id: TASK-74332
title: 'act2entry: Act 2 entry saves (earned Andariel kill + hop to Lut Gholein, both classes)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T18:33:00Z'
labels:
  - bot
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 68725000
card: "act2entry"
no_milestone: "owner goal 2026-12-12 Act 2 working; coordinator-run"
branch: agent/act2entry
lane: next
verified: U
controls: TODO
result: "Both classes reached Lut Gholein from the earned before_andariel save on the M4 lab engine, writes after start 0 (Paladin seed 3631 job 20261212-133709-224589-388249; Sorceress seed 3620 job 20261212-133805-225774-1f8c16); act2_entry split snapshots saved; NOT promoted to the corpus (d2splits promote refuses a stop-after-split run without writes_after_start; runner fix needed). Verified on the lab engine, not the real game."
owns:
  - "internal/splits/splits.json"
  - "tools/provingground/scenarios/earnedsave.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "docs/probes/test-characters.md"
  - "docs/probes/act2-entry-2026-12-12.md"
  - "data/seeds/heldout.d/act2entry.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 split act2_entry exists (when after sisters_to_slaughter, area 40)
- [x] #2 rows act2entry.<class>.from-earned-save with registered seeds
- [x] #3 Paladin run reaches Entered Lut Gholein, writes after start 0, corpus set captured, or stop point reported
- [x] #4 Sorceress same
- [x] #5 test-characters.md rows added
<!-- AC:END -->
