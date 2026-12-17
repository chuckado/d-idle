---
id: TASK-43301
title: 'w-act5: Baal walk, portal retry and wave block set for Act 5'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T21:51:00Z'
updated_date: '2026-12-15T20:52:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 41601000
card: "w-act5"
branch: agent/w-act5
lane: next
verified: U
evidence: "merged via queue #2870 (commit daf1400, 2026-12-11); not verified live"
owns:
  - "internal/boss/waves.go"
  - "internal/boss/act5.go"
  - "internal/boss/waves_test.go"
  - "internal/boss/sim_test.go"
exclusive: []
contracts: []
result: 'W-BAALWALK and W-WAVES done (offline, fakes only, not verified live); W-ACT4SEALS and Decrepify not done. Red on the old code (scratch copy plus no-behaviour shims): TestRunWavesWalkingBaalIsWaitedFor "the loop attacked Baal in his walking form (class 559)"; TestRunBaalRetriesThePortalClickUntilItOpens "wanted area 132, in 131 uses [563]"; TestRunBaalGivesUpOnThePortalAfterThirtySeconds "portal clicked 1 times"; TestRunWavesFightsAStragglerOutsideTheRectangle "run timed out"; TestRunWavesRaisesWhenTheWaveStalls "got run timed out"; TestBlocksWaveBoundary. Build-specific: none. effcfg bfaf8094fdc6 unchanged.'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Baal class 559 is waited for, never attacked; portal click retried every 2 s for 30 s
- [x] #2 wave block set (octagonal 63 of Baal) fought; stall raises ErrWaveStalled after 60 s
- [x] #3 effcfg hash bfaf8094fdc6 unchanged
<!-- AC:END -->
