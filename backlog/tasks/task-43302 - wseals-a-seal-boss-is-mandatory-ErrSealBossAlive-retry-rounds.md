---
id: TASK-43302
title: 'wseals: a seal boss is mandatory (ErrSealBossAlive, retry rounds)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T21:55:00Z'
updated_date: '2026-12-15T20:52:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 42101000
card: "wseals"
no_milestone: "0.1.8 Group 1 card W-ACT4SEALS"
branch: agent/w-seals
lane: next
verified: U
evidence: "merged via queue #2871 (commit d90eae0, 2026-12-11); not verified live"
owns:
  - "internal/boss/seals.go"
  - "internal/boss/seals_alive_test.go"
  - "internal/boss/sim_test.go"
  - "internal/boss/act4_test.go"
exclusive: []
contracts: []
result: "W-ACT4SEALS offline, not verified live. OpenSeals now keeps RetryRounds (3) rounds over seal bosses not confirmed dead (not seen counts as alive; groups already open at resume are revisited, not presumed dead) then returns ErrSealBossAlive (wraps ErrBossNotFound so cmd/d2bot mapBossErr retries it), no DiabloWait poll; openSeal runs ClearAround before a repeat click (D73 Q13). NOT done: sealPos note-and-error (changes missing-preset behaviour; left for a follow-up). Seal executor is class agnostic, Paladin/Sorceress rows differ only in boss life. Red on old code (shims for ErrSealBossAlive and RetryRounds): TestOpenSealsBossSurvivesFirstRetryIsRetriedUntilDead (res Unkilled [Grand Vizier of Chaos] err nil), TestOpenSealsBossNeverDiesReturnsSealBossAlive (want ErrSealBossAlive got nil), TestOpenSealsBossNotSeenIsNotConfirmed (got nil), TestOpenSealClearsAroundBeforeRetry (no ClearAround between the two clicks). Follow-up (coordinator rule check): before ErrSealBossAlive, if no boss was seen alive, wait for Diablo (boss died unseen still counts, D73 Q15) and continue if he comes. Red on tip a3e4f8f7c at runtime: TestOpenSealsRerunFightsLivingBossOfOpenSeals (Bosses [] , boss presumed dead), TestOpenSealsBossDiedUnseenButDiabloIsHereContinues (Unkilled [Lord De Seis], err ErrSealBossAlive), TestOpenSealsResumesAndSkipsOpenGroups changed (did not revisit the open vizier room). effcfg hash bfaf8094fdc6. Drill drill.act4.seals not run."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Boss left alive gives ErrSealBossAlive after retry rounds, no Diablo poll
- [x] #2 new tests red on old code
- [x] #3 effcfg hash bfaf8094fdc6
<!-- AC:END -->
