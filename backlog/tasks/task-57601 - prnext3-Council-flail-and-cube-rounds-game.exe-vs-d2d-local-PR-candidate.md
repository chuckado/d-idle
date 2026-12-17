---
id: TASK-57601
title: 'prnext3: Council flail and cube rounds, game.exe vs d2d (local PR candidate)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T07:40:00Z'
updated_date: '2026-12-15T20:54:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-lab
dependencies: []
priority: medium
ordinal: 56401000
card: "prnext3"
no_milestone: "one-off research note"
branch: agent/prnext3
lane: next
verified: U
evidence: "merged via queue #2887 (commit 063c02d, 2026-12-11); not verified live"
owns:
  - "docs/research/prnext3-council-rounds-2026-12-11.md"
  - "docs/upstream/drafts/council-rounds.md"
  - "docs/research/data/prnext3-*.txt"
  - "tools/emu/pn3_*"
  - "tools/emu/council_rounds.expect"
exclusive: []
contracts: []
result: "Council flail and cube rounds: game.exe counts players by the act of their own level over the whole game and ends the flail round only when a flail dropped; d2d differed. Differential 241 of 483 checks differ before, 0 after (game.exe code under the emulator vs d2d test through act3_kill); local fork branch didle/council-rounds-pr pushed to the private remote only; independent verifier not run; not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace answers what game.exe does at the Council deaths and what d2d does
- [x] #2 Differential with before > 0 and after 0 on the fork branch
- [x] #3 Draft with a how-this-could-be-wrong section
<!-- AC:END -->
