---
id: TASK-68701
title: 'cleanupmed: join bootOnFake, runSim and pacing loops before their dirs go'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T23:40:00Z'
labels:
  - bot
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 68501000
card: "cleanupmed"
branch: agent/cleanupmed
lane: next
verified: offline
evidence: "merged via queue #3011 (commit c59c48c, 2026-12-12). Re-run on this checkout: go test -p 1 -count=1 -run TestStartRunJoinsBeforeTheDirsGo ./cmd/d2bot (ok, startrun_test.go:20) and -run TestPacingEndToEnd ./cmd/d2dview (ok, pacing_test.go:197). Offline; not verified live."
owns:
  - "cmd/d2bot/d2dbackend_test.go"
  - "cmd/d2bot/main_test.go"
  - "cmd/d2bot/ladder_test.go"
  - "cmd/d2bot/play_test.go"
  - "cmd/d2bot/startrun_test.go"
  - "cmd/d2dview/pacing_test.go"
result: "Cleanup-order audit MED rows 6-9, 11, 12, 14 fixed (startRun helper joins bootOnFake, VaultKeep and runSim; rig.Wait for ladder tests; WaitGroup in TestPacingEndToEnd); rows 13, 15 and the LOW rows untouched. Proved with a hold hook (TestStartRunJoinsBeforeTheDirsGo, fails without the join). Offline tests only, not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the cleanup-order audit (MED rows) found loops stopped but not joined before the temp dirs go. Done when: each rig joins on every exit path.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 bootOnFake, runSim, pacing joined and proven
<!-- AC:END -->
