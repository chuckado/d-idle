---
id: TASK-31290
title: 'decomp61b: independent verification of the Fire Hit to-hit PR candidate (decomp61)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T21:00:00Z'
updated_date: '2026-12-10T21:00:00Z'
labels:
  - d2d
  - d2d-measure
milestone: m-18
dependencies: []
priority: medium
ordinal: 31290000
card: "decomp61b"
branch: agent/decomp61b
lane: next
controls: "free: docs-only verification (emulator and a scratch d2d build, no game run)"
result: "Closed by owner chat 'all of them' 2026-12-12 (all criteria evidenced on main): docs/research/decomp61b-fire-hit-verify-2026-12-10.md: VERIFIED WITH CHANGES. Fire Hit rolls (0x5caed3) before its S1 overlay (0x5caf08), instant read at 0x57dba2 from FUN_005dead0 gives the A1 rating (Sand Raider 1: 213, d2d 305); but the flurry rows (sandraider6-10, seq_sandraiderflurry, 3 events) roll hits 2 and 3 with S1 once an earlier hit of the swing landed, so the one-line fix is wrong there; fix = per-swing flag (A1 until a hit, then S1). decomp61 differential reproduced on didle/line-20261209 (ROLL 30 -> 0, static first-roll check only); test_s1_strike passes either way and needs updating; upstream unchanged, merge-tree clean; offline, not verified live"
owns:
  - "docs/research/decomp61b-fire-hit-verify-2026-12-10.md"
exclusive: []
contracts: []
evidence: "docs/research/decomp61b-fire-hit-verify-2026-12-10.md (85 lines, sections at lines 7,18,33,43); merge bbf2aa947 'Merge agent/decomp61b'"
verified: offline
closed_by: owner 2026-12-12 chat 'all of them'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp61 proposes an upstream d2d PR (Fire Hit rolls with the A1 attack rating); the PR proof standard needs an independent re-derivation from the real entry before anything is drafted for posting. Done when: a verdict doc with commands and evidence exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 verdict doc with V read / V run evidence, the touched monsters, upstream state and rebase check
<!-- AC:END -->
