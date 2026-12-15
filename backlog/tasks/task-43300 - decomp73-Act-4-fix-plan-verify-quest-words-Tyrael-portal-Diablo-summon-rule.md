---
id: TASK-43300
title: 'decomp73: verify the Act 4 fix plan under the emulator (quest words 26/27, Tyrael portal, Diablo summon rule)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T21:00:00Z'
updated_date: '2026-12-10T21:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4330000
card: "decomp73"
no_milestone: "settles the S/U items of the act4plan card list before anyone codes the Act 4 fixes; a one-off decomposition"
branch: agent/decomp73
lane: next
verified: U
owns:
  - "docs/research/decomp73-act4-verify-2026-12-10.md"
  - "tools/emu/d73_*"
  - "docs/research/data/decomp73-*"
exclusive: []
contracts: []
evidence: "tools/emu/d73_*: game.exe records (word 26 = Terror's End, 27 = Hellforge), the two act-tab functions FUN_004a2220 / FUN_0049c760, the Tyrael portal chain 5b4670/5b45e0/5b5840/5b5880 (72 cases), the seal chain with real seal objects (bosses bound by FUN_005a49b0 index 36-38, exactly three counted deaths, release, Diablo after the timer)"
result: "A4-2 settled by V run: game.exe word 26 = Terror's End (quest log Act V tab reads word 26 bit 0), word 27 = Hellforge, word 28 bit 0 opens the waypoint tab; docs/saves.md:33 labelled the bot's word 27, its data fits game.exe. A4-1: a click on object 566 is enough (gate: expansion, act IV, word 26 bit 0 or 13); no walk-in trigger. A4-3: Diablo needs five seals plus exactly three deaths of the three seal bosses (bound by FUN_005a49b0 super unique 36-38), nothing else counts. No d2d deviation proven, no PR candidate. Verified under the emulator on the worker host; no live game."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Run game.exe's own Act 4 quest code under the emulator to settle A4-2 (which quest word is Terror's End and which the Hellforge, and the conflict with docs/saves.md:33), A4-1 (what entering object 566 needs) and A4-3 (the Diablo summon rule), then the other S/U items of docs/research/act4-fix-plan-2026-12-10.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 A4-2 settled with a V run and the saves.md:33 conflict resolved
- [x] #2 A4-1 and A4-3 settled from the real entry of the operate functions
- [x] #3 The other S/U items classified; what changes in the fix plan stated
<!-- AC:END -->
