---
id: TASK-29513
title: 'refuted58: mark the Duriel Holy Freeze 1/4/8 claim refuted'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T15:49:00Z'
updated_date: '2026-12-15T20:43:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 28278000
card: "refuted58"
no_milestone: "docs housekeeping"
branch: agent/refuted58
lane: next
verified: U
evidence: "merged via queue #2687 (commit 2cb4cc6, 2026-12-10); not verified live"
result: "Docs only, offline. decomp58 (1/4/8), decomp58b and the upstream draft are marked REFUTED by decomp58c; game.exe gives Duriel Holy Freeze level aip1 = 5/5/6, d2d already equal; bot findings B1/B2/U1 and matrix text marked refuted (correct: slow -42/-42/-44, reach 10/10/11). Fork branch didle/duriel-hf-level (97f17f906) must NOT go upstream. What the trace got wrong: the oracle ran only the skill start FUN_005701b0 on a fresh Duriel and skipped the call just before it in his think FUN_005f67b0, FUN_0056deb0(unit, skill, aip1[difficulty], 1), which sets the level to aip1; method fix: run the oracle from the entry of the function whose behaviour is claimed, not a callee, and read every call before the one traced."
owns:
  - "docs/research/decomp58-duriel-holy-freeze-level-2026-12-10.md"
  - "docs/research/decomp58b-duriel-hf-differential-2026-12-10.md"
  - "docs/upstream/drafts/duriel-hf-level.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 refuted banners on decomp58, decomp58b and the draft
- [x] #2 bot findings B1 B2 U1 and matrix text marked refuted
<!-- AC:END -->
