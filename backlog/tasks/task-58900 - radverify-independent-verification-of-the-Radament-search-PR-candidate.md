---
id: TASK-58900
title: >-
  radverify: independent verification of the Radament search PR candidate
  (prnext4)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T14:00:00Z'
updated_date: '2026-12-15T20:57:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 58900000
card: "radverify"
no_milestone: "verification of an upstream PR candidate"
branch: agent/radverify
result: "PASS WITH CHANGES (draft text only) on fork 9a41ebc26: oracle from the real entry re-run byte-identical (864 rows, .inc equal); fresh d2d test build 48 mismatches before, 0 after, act2_search/think_quest/monster_ai ok; game.exe makers FUN_005a48c0/5a4940/5a49b0 run in the rig and write 0xd/0x9/0xb (bit 8 only via FUN_005a0320), real search drops them outside Normal; control block cannot touch the flags; one difficulty per game on both sides. Changes: correct the makers-abort wording, cite disassembly not private oracles, optionally use the real makers. Offline (emulator and d2d test on the worker host), not verified live"
lane: next
verified: U
evidence: "merged via queue #2909 (commit 6d2d21d, 2026-12-11); not verified live"
owns:
  - "docs/probes/radament-search-verification-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier for the upstream PR candidate "Radament search outside Normal" (card prnext4, private fork branch tip 9a41ebc26): PASS / PASS WITH CHANGES / FAIL with evidence lines, attacking the hand-set state first. Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 game-side oracle re-run from the real entry and compared with the branch's expect file and test rows
- [x] #2 the candidates' +0x16 flags checked against game.exe's own makers (read and run)
- [x] #3 every control-block byte the search reads listed from the disassembly; the co-op difficulty source read on both sides
- [x] #4 d2d before/after re-run from a fresh build of the touched test targets on the worker host
- [x] #5 verdict written with evidence lines
<!-- AC:END -->
