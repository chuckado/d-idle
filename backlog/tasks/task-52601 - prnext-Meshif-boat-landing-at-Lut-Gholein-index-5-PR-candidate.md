---
id: TASK-52601
title: 'prnext: Meshif boat landing at Lut Gholein index 5 (PR candidate)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T02:47:00Z'
updated_date: '2026-12-15T20:49:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-lab
milestone: m-18
dependencies: []
priority: medium
ordinal: 50303000
card: "prnext"
branch: agent/prnext
lane: next
verified: U
evidence: "merged via queue #2835 (commit 62fce5e, 2026-12-11); not verified live"
result: "docs/research/pn-meshif-boat-landing-2026-12-10.md: Meshif A3 boat lands at Lut Gholein index 0 in d2d but index 5 (harbour) in game.exe; differential from the real 0x38 entry (V run, stubs listed), 8 of 24 rows differ before and 0 after on fork branch didle/meshif-arrival-pr (3cbed021d, private remote); draft docs/upstream/drafts/meshif-boat-landing.md; independent verification pending, not verified live"
owns:
  - "docs/research/pn-meshif-boat-landing-2026-12-10.md"
  - "docs/upstream/drafts/meshif-boat-landing.md"
  - "docs/research/data/pn-act-hop-expect.txt"
  - "tools/emu/pn_spawns.py"
  - "tools/emu/pn_meshif.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Meshif's boat lands the hero at the wrong spawn index. Done when: trace, draft and fork branch exist; independent verifier pending.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace and draft written, d2d fix on private fork branch pushed
<!-- AC:END -->
