---
id: TASK-1800
title: 'palgate: Paladin Andariel gate level, confirmation and level-versus-gear separation'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T14:15:00Z'
labels:
  - bot
  - probe
  - gate
milestone: m-25
dependencies: []
priority: medium
ordinal: 756000
card: "palgate"
branch: agent/palgate
lane: next
verified: live
controls: "1 claim: Paladin Andariel gate level in the arena, direction only (CHEATED setup). 2 event: boss run ends (kill, death or 20 virtual minutes); no boss decision is VOID. 3 hero: Paladin paladin-normal30-v2, played-level-up life and mana by SETUP, merc on, setup gold, from town. 4 gear: tier table T18 or T10 read back worn (worn_start_ok), nothing from drops. 5 seeds: 1400-1409, 1410-1417, 1420-1427 fresh, registered first, each once. 6 code: main a2bd5b9f3 plus this branch, one bot and d2d sha across all cells, retreat knob on. 7 clock: 20 virtual minutes, lockstep lab on the M4 Mac, at most 2 cells at once. 8 judge: runner verdict per cell. 9 can fail: RED cells in every arm. 10 rule written before the run: 8 of 10 at 18/T18 is the yardstick; arms separate level and gear by kills with Clopper-Pearson intervals."
evidence: "docs/probes/paladin-gate-confirm-2026-12-05.md; 34 Mac lab cells, writes after start 0, worn set read back in each"
result: "Paladin clvl 18 T18 with the crowd: 7 of 10 kills (95 percent 35 to 93), the 8-of-10 rule is NOT met. Separation: clvl 18 T10 6 of 8, clvl 16 T10 3 of 8 (T18 at clvl 16 is refused by the runner, so arm a became T10): level matters more than the tier. Proposal in the doc: floor 18, gate 20 after a 10-seed confirmation. Verified live on the Mac lab. No gate data edited."
owns:
  - "docs/probes/paladin-gate-confirm-2026-12-05.md"
  - "data/seeds/heldout.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 10 fresh seeds at clvl 18 T18, kills of 10 with interval
- [x] #2 separation arms clvl 16 T18 and clvl 18 T10, 8 seeds each
- [x] #3 probe doc with recommended gate row
<!-- AC:END -->
