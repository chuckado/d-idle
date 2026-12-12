---
id: TASK-42500
title: 'w-act3: Council roster 345/345/346 and click the Durance stairs (386)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - bot
  - bot-fix
milestone: m-5
dependencies: []
priority: medium
ordinal: 42500000
card: "w-act3"
branch: agent/w-act3
lane: next
verified: U
owns:
  - "internal/boss/act3.go"
  - "internal/boss/act3_test.go"
  - "cmd/d2bot/objects.go"
  - "cmd/d2bot/objects_stairs_test.go"
  - "internal/task/act3.go"
  - "internal/task/act3_test.go"
  - "internal/bot/campsim_objects_test.go"
exclusive: []
contracts: []
result: "Council scripts match the spawned classes 345/345/346 (the dead class 347 script cost about 95 s per run); a new objLeave row 'Durance stairs' (class 386) waits for mode 2 (12 s) then clicks, and a node after the orb smash takes it. Offline tests (Paladin and Sorceress rows) green; not verified live (drill.act3.council and drill.act3.orb-stairs are the night checks). Red-before evidence (scratch worktree on origin/main, new test files only plus no-behaviour shims for names that did not exist: councilRoster={345,346,347}, task.Durance1, empty objOperableMode; scratch deleted): old code FAILS at runtime: boss TestCouncilRosterMatchesSpawnedClasses ('roster [345 346 347] want [345 345 346]'), TestRunCouncilKillsSpawnedRosterWithoutIdling paladin and sorceress ('High Council 3: boss not found in the arena'); task TestAct3CampaignWithReader, ProxiesOnly, RestartAtEveryNode, OptionalQuests ('travelled to Durance without clicking the stairs'); d2bot TestObjSpecsDuranceStairsIsALeave, TestDuranceStairsWaitForModeTwo (Paladin, Sorceress), TestDuranceStairsNeverOpenIsRetryable ('not implemented' without the row; with the row but no wait: 'the click did not change the area', click at mode 0). New code: all pass. OPEN FINDING (decomp74 recheck, U): the class-only Council match can pick a company unit (same classes 345/346, no quest record 0x13), so the Flail waits for a leader death; a fix is a unique-preferring pick in internal/boss/run.go runner.find (prefer UniqueNo>=0 or Name!=\"\", fall back to first alive match), tested red-before, no config-hash change (bfaf8094fdc6), but run.go is outside this card owns, so it is not done here. Comments in act3.go and the test roster uniques now follow the recheck (V run: leaders are SU 26, 27, 29)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: V runs decomp68 and decomp74: Travincal has classes 345, 345, 346 only, and nothing clicks the Durance stairs after the orb break. Done when: both fixed, tests green, effcfg hash unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Council roster is data and matches the spawned classes; the run no longer idles on a class 347 script
- [x] #2 objSpecs row Durance stairs (386, objLeave) waits for mode 2 before the click, and a task node takes it after the orb smash
- [x] #3 effcfg --app --check prints bfaf8094fdc6; preflight-local clean
- [ ] #4 Live: drill.act3.council and drill.act3.orb-stairs (night, CHEATED setup)
<!-- AC:END -->
