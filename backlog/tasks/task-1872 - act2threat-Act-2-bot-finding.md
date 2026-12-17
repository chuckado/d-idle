---
id: TASK-1872
title: 'act2threat: Act 2 runners and shooter peak: runnerAIs lists Act 1 AIs only, ShooterPeak reads percent columns'
status: Proposed
assignee:
  - pro-runner
created_date: '2026-12-05T13:00:00Z'
updated_date: '2026-12-13 22:35'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-1732
priority: medium
ordinal: 739000
card: "act2threat"
no_milestone: "from the Act 2 fidelity bot findings"
lane: next
branch: agent/land019-p9
owns:
  - "internal/combat/threat.go"
  - "internal/combat/act2threat_test.go"
  - "internal/combat/evidence_test.go"
  - "internal/combat/mercfield_test.go"
exclusive: []
contracts: []
result: "Runs() now reads the monstats Run column (or Flying), no AI name list; ShooterPeakPct raises the percent-column peak to the missile and skill record sizes (new ShooterPeakRecords, unknown names error naming the row). Offline tests only (combat package); NOT verified live (nothing verified live); one bot-package failure, TestCorpseResetAfterFailedTriesAndTakenInTown, passed alone on rerun; real Run values and base-level record damage (monster skill level scaling) unverified. Build-flexibility: pure data, build-independent."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
threat.go:162-164 runnerAIs holds only Act 1 AIs (zombie, brute, bloodhawk, corruptrogue, corruptlancer, arach), so Runs() is false for the Act 2 monsters whose think closes on a retreating hero: Panther Woman (Run 10 to 13, pace 75), Sand Leaper, Claw Viper charge, Scarab charge, Vulture, Greater Mummy approach, Vampire back-off. The step back and the walk away rules then treat them as outwalkable. ShooterPeak (threat.go:145-160) reads the A1MaxD column in percent units and misses skill and missile records (vampirefireball, meteor, UnHolyBolt, pot clouds), so peaks are underestimates. Source: act2-monster-fidelity-a-desert section 8 B1 and B4, c-late section 9 B2 and B4. Land after monrange (TASK-1732) and coordinate with monkite (TASK-1734). Build flexibility: the fix is data (a row or field in the monster table, plan data or combat profile), never a monster name or class check in Go; unknown rows return an error that names the row; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Runner status comes from a data field of the monster table (AI plus pace or Run columns), not a name list in Go; the Act 2 runners above are covered
- [x] #2 ShooterPeak uses the real record size of the missile or skill, not a percent column, and a unit test covers one Act 2 row
- [x] #3 Tests run for the default Sorceress and one other build; the card result says what is verified live and what is not
<!-- AC:END -->
