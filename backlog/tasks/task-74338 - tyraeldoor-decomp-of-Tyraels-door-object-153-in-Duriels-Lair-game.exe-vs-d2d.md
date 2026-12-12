---
id: TASK-74338
title: 'tyraeldoor: decomp of Tyrael''s door (object 153) in Duriel''s Lair, game.exe vs d2d'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T20:17:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 68728000
card: "tyraeldoor"
no_milestone: "docs-only decomposition"
branch: agent/tyraeldoor
lane: next
verified: U
owns:
  - "docs/research/decomp-tyrael-door-2026-12-12.md"
exclusive: []
contracts: []
result: "Static decomp, not run: trigger is the Duriel-death handler FUN_0059d050 (0x59d15c) that sets object 153 to OP via the door id InitFn 38 keeps in data+0x2c; d2d has no door step. V read only (no V run); patch about 25 lines proposed, not applied; no PR candidate. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace doc with Q, deviation, proposed patch, differential idea, wrought needs
<!-- AC:END -->
