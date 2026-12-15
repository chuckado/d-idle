---
id: TASK-19906
title: 'meleefloor: is 180 max life at clvl 7 the right melee floor of the underground_passage road'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T17:00:00Z'
labels:
  - bot
  - model-check
milestone: m-21
dependencies:
  - TASK-19905
priority: medium
ordinal: 18205000
card: "meleefloor"
branch: agent/meleefloor
lane: next
verified: U
result: "docs/research/admission-melee-floor-2026-12-08.md: the melee row (180 life at clvl 7, level 7) came from one SME-guessed incident (a clvl 8 Paladin with 69 life, zero vitality) and an unexplained 110 to 180 step (toolstrade75); 180 at clvl 7 is above the all-vitality ceiling of Paladin, Amazon and Assassin (V charstats arithmetic). Recommends 120 at clvl 7 (U) with a paired Proving Ground proof on level.fresh-andariel-a/b seeds 2600 to 2605, not launched. Docs only, offline, not verified live."
controls: TODO
owns:
  - "docs/research/admission-melee-floor-2026-12-08.md"
exclusive: []
contracts: []
evidence: "docs/research/admission-melee-floor-2026-12-08.md on origin/main"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: every melee build table fails the underground_passage road (31 of the reach flags). Done when: the evidence for 180 and 7 is traced and a floor is recommended with a proof plan.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 research doc traces where 180 and 7 came from, tagged V/S/U
- [x] #2 recommended floor (number and clvl) and the table-versus-floor answer
- [x] #3 Proving Ground proof plan with scenario ids and seed counts, not launched
<!-- AC:END -->
