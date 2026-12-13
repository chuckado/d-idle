---
id: TASK-36770
title: 'decomp70: Act 5 end to end for earned runs, game.exe against d2d against bot'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T19:00:00Z'
updated_date: '2026-12-10T19:00:00Z'
labels:
  - d2d
  - d2d-measure
milestone: m-18
dependencies: []
priority: medium
ordinal: 36770000
card: "decomp70"
branch: agent/decomp70
lane: next
controls: "free: docs-only decomposition (reading trace, no emulator run, no game)"
result: "Closed by owner chat 'all of them' 2026-12-12 (all criteria evidenced on main): docs/research/decomp70-act5-2026-12-10.md: Act 5 quest, gate, wave and next-difficulty rules from the upstream game.exe notes cross-read with d2d source and MPQ tables (S / V read d2d / D, nothing V run): Tyrael portal object 566 needs a click after the talk; Ancients credit needs clvl (difficulty+1)x20 on the Summit, no Nihlathak gate, portal or death resets in place; Summit stairs are object 547 (nav models a tile); throne waves need no monster within 64 of Baal (superuniques 61..65), Baal becomes class 559 and the Chamber portal opens only after he walks in; Baal credit only inside the Chamber; Rescue cages are not clickable; no d2d deviation proven, no PR candidate; bot risks B1 to B11 ranked; offline, not verified live"
owns:
  - "docs/research/decomp70-act5-2026-12-10.md"
exclusive: []
contracts: []
evidence: "docs/research/decomp70-act5-2026-12-10.md (133 lines, sections at lines 7,20,40,51); merge b3b1c1c33 'Merge agent/decomp70'"
verified: offline
closed_by: owner 2026-12-12 chat 'all of them'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: earned Act 5 (Harrogath arrival to Baal and the next difficulty) was never decomposed against game.exe; the bot's Act 5 code and docs/act5.md predate the upstream quest notes. Done when: a trace doc lists the gate, wave and transition rules with tags, bot findings ranked, a drill recipe and matrix updates.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with S / V read d2d / D tags and no claim of V run
<!-- AC:END -->
