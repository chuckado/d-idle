---
id: TASK-2837
title: 'act4fid: Act 4 Normal monster fidelity, game.exe vs d2d, chart and matrix rows'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-06T15:00:00Z'
updated_date: '2026-12-06T16:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 736000
card: "act4fid"
no_milestone: "fidelity matrix for the rest of the acts (Acts 3 and 5 are separate cards)"
branch: agent/act4fid
lane: next
verified: U
owns:
  - "docs/research/act4-monster-fidelity-2026-12-06.md"
  - "docs/research/data/act4-fidelity-chart.json"
  - "docs/research/data/act4-pop-summary.txt"
  - "docs/research/data/fidelity-chart-act1-2.json"
  - "docs/research/fidelity-matrix.md"
  - "tools/research/build_fidelity_chart.py"
  - "tools/research/check_fidelity_chart.py"
  - "tools/emu/a4_*"
  - "backlog/merge-lines/agent-act4fid.txt"
evidence: "python3 -I tools/research/build_fidelity_chart.py and check_fidelity_chart.py (ok: 105 families); emulator runs of 2026-12-06 listed in section 14 of the doc"
result: "Act 4 Normal: 20 chart rows, 4 MATCH, 1 DEVIATES (Diablo think 72 of 3,000, covmonai2 D4 / D5), 15 UNTESTED. V run this card: game.exe room fill of lids 104 to 108 (6,286 units), 6,124 plain units 0 differ against the fork head stats, 60,000 fresh think cases for 20 AIs replayed through the head's rules::mon_think (0 differ except Diablo 72), animation rate on the 32 Act 4 rows 71,535 cases 0 differ. NOT run: skill outcomes (Inferno, knight casts, nest, eat, spider), missile records and flight, pack integration, d2d population per room, the newer fork line. Bot finding B1: Finger Mage rule in internal/combat/rules.go is wrong in Normal and Nightmare. No PR candidate. Nothing run live, nothing pushed or posted. Overlaps (builder, checker, matrix, combined chart) with the Act 3 and Act 5 cards: merge by hand."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked for the fidelity matrix for the rest of the acts; Act 4 Normal, same method and layers as the Act 1 audit. Done when: the trace doc, chart data, matrix updates and tools exist, the combined chart rebuilds and the checker passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/act4-monster-fidelity-2026-12-06.md with class list, per-family verdicts, deviations, ranked open layers, bot findings, drill recipe
- [x] #2 docs/research/data/act4-fidelity-chart.json in the Act 1 cell schema; builder and checker take Act 4 and pass
- [x] #3 fidelity-matrix.md rows updated as UPDATE 2026-12-06 lines
- [x] #4 emulator differentials run for stats, think, mode rate and the game-side population (V run); the rest marked UNTESTED
<!-- AC:END -->
