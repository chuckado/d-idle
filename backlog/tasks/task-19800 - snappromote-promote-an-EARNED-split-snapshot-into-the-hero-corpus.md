---
id: TASK-19800
title: 'snappromote: promote an EARNED split snapshot into the hero corpus'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T14:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-lab
dependencies: []
priority: medium
ordinal: 15004300
card: "snappromote"
no_milestone: "follows earnedsnap and splitbandy"
branch: agent/snappromote
lane: next
verified: U
owns:
  - "internal/splits/snap/promote.go"
  - "internal/splits/snap/promote_test.go"
  - "cmd/d2splits/main.go"
  - "docs/process/test-heroes.md"
evidence: "offline Go tests only; no live run"
result: "d2splits promote copies an EARNED split snapshot into the hero corpus (pre.from_save resolves it) after checking manifest, set.json, hashes and the source run results.json (EARNED tag, no gear/CHEATED tag, writes_after_start recorded and 0), never overwrites, refuses a corpus in the repo, prints the test-characters row. Offline tests with two classes; run on the copied Paladin 2620 snapshot into a scratch corpus. NOT verified live: a game load of a promoted save (first live check of pre.from_save from a split snapshot)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the 36 official Andariel cells read Unverified until a played clone before Andariel exists (docs/probes/earned-snapshots-2026-12-08.md). Done when: see the criteria.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2splits promote with manifest, hash and results.json checks and refusals, tests for two classes
- [x] #2 test-heroes.md 3a documents the command
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
