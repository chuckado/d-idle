---
id: TASK-74317
title: 'lanedoc: where whole-repo and stress runs go (long lane, not main)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T15:22:00Z'
labels:
  - docs
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 68721000
card: "lanedoc"
branch: agent/lanedoc
lane: next
verified: U
owns:
  - "docs/agents/rules-short.md"
exclusive: []
contracts: []
result: "Docs only. Added rule 13 (long lane for whole-repo, -count/-cpu and -race runs; main lane kept for short single-package runs and the gate) and rule 14 (why) to docs/agents/rules-short.md. Verified: the lane flag and the lockrun BUILDER refusal were read in the labrun help (`labrun --help`) and in the ops lockrun source (V); not run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lane rule for agents after the 2026-12-12 gate slowness. Done when the rule and its reason are in rules-short.md and the card result is true.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rules-short.md states the long-lane rule for whole-repo and stress runs
- [x] #2 the main lane is named for short single-package runs and the gate
<!-- AC:END -->
