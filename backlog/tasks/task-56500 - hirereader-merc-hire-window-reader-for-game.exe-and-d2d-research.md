---
id: TASK-56500
title: 'hirereader: merc hire window reader for game.exe and d2d (research)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T06:17:00Z'
labels:
  - docs
  - research
  - unverified-live
  - lane-lab
dependencies: []
priority: medium
ordinal: 5650000
card: "hirereader"
no_milestone: "one-off research note"
branch: agent/hirereader
lane: next
verified: U
owns:
  - "docs/research/merc-hire-reader-2026-12-11.md"
  - "tools/emu/hrr_chain.py"
  - "tools/emu/hrr_model.py"
  - "tools/emu/hrr_run.sh"
exclusive: []
contracts: []
result: "Trace and reader spec for the merc hire window on game.exe and d2d: the list is ten (name id, seed) client entries at 0x7c0c85 and the rows follow from the hireling table (emulator chain, 15,120 offers, 0 differ). No PR candidate. Docs and tools/emu only, not run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace answers where the hire list lives in game.exe and what d2d does
- [x] #2 Reader spec, test plan, live capture recipe and cards
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
