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
dependencies: []
priority: medium
ordinal: 68725000
card: "act2entry"
no_milestone: "owner goal 2026-12-12 Act 2 working; coordinator-run"
branch: agent/act2entry
lane: next
verified: U
controls: TODO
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
- [ ] #1 split act2_entry exists (when after sisters_to_slaughter, area 40)
- [ ] #2 rows act2entry.<class>.from-earned-save with registered seeds
- [ ] #3 Paladin run reaches Entered Lut Gholein, writes after start 0, corpus set captured, or stop point reported
- [ ] #4 Sorceress same
- [ ] #5 test-characters.md rows added
<!-- AC:END -->
