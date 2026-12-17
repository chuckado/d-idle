---
id: TASK-74802
title: >-
  ignorerace: Fighter.ignores map read without a lock crashes the bot
  (concurrent map read and map write)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T09:04:00Z'
updated_date: '2026-12-17T10:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 68949000
card: "ignorerace"
no_milestone: "bot crash fix"
lane: next
fixes: main-red
verified: U
branch: agent/ignorerace
result: "merged, not verified live: Fighter.ignores guarded by imu RWMutex; race test two builds"
evidence: "TestIgnoreRaceReadersVsWriters fails under go test -race before the fix, passes after; nice -n 19 go vet ./internal/combat; GOOS=windows go vet ./internal/combat; go test -count=1 -p 1 ./internal/combat ok (2 skips, pre-existing)"
owns:
  - "internal/combat/reach.go"
  - "internal/combat/fight.go"
  - "internal/combat/fighter.go"
  - "internal/combat/ignorerace_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Observed live on the earned drain of 2026-12-17, tip a3f2e9006 (portalearly #3490 + escapelog on main; suspect the adapters of those cards, U, the same code ran 6 h per seed on earlier tips): Paladin seed 6120 (level.fresh-andariel-b-recert, worker host, written by lane-lab) crashed the bot at 03:34 EST after 3.5 h wall at clvl 18, ending the run VOID (no measured event). Log line (out/level.fresh-andariel-b-recert_Paladin_6120.bot.log line 730772 in the run dir ~/.cache/andyrecert/night-2026-12-17/level.fresh-andariel-b-recert-6120/): 'fatal error: concurrent map read and map write' goroutine 56 [running]: combat.(*Fighter).ignoredNow (internal/combat/reach.go:60) <- Fighter.IsIgnored (reach.go:57) <- main.fighterAdapter.IsIgnored (cmd/d2bot/adapters.go:60) <- bot.(*Runner).hostileNear (internal/bot/observe.go:716) <- bot.(*Runner).resInputOpt (internal/bot/resource.go:31); created by main.startEther (cmd/d2bot/etherwire.go:178, 189). Cause (confirmed by the coordinator reading the code): ignoredNow reads f.ignores with no lock while ignore (reach.go:76-83) writes it from the fight loop; fight.go:531 reads it too. Fix (lane-bot plan, coordinator 2026-12-17): an RWMutex imu on Fighter, taken at ignoredNow, ignore, IgnoreFor, IgnoredTargets, ForgetIgnored and at the fight.go:531 read; cmd/d2bot/adapters.go is not touched. Test: race-detector test of IsIgnored vs ignore/Clear, two builds (AGENTS.md build flexibility). Run go test -race on the single package internal/combat only (not whole repo on the small box). Same seeds 6120 (Paladin) and 6117 (Sorceress, ended VOID by a campaign stall, separate) are rerun by lane-lab after the fix merges, not before. Done when the box is ticked, preflight clean, result says merged not verified live until an earned run passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fighter.ignores is no longer read or written without synchronisation: IsIgnored (called from the ether goroutine via fighterAdapter.IsIgnored and bot.hostileNear) and ignore/Clear (fight loop) are safe under go test -race, with a test that runs IsIgnored against ignore and Clear concurrently for two builds (the default Sorceress and a Paladin), failing before the fix and passing with -race after
<!-- AC:END -->
