---
id: TASK-42600
title: 'w-act4: swap Act 4 quest words 26/27 to game.exe order and click Tyrael portal 566 for the A4->A5 hop'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T22:00:00Z'
updated_date: '2026-12-10T22:00:00Z'
labels:
  - bot-fix
  - bot
  - unverified-live
  - lane-bot
dependencies: []
priority: high
ordinal: 4260000
card: "w-act4"
no_milestone: "0.1.8 Group 1 cards W-A4WORDS and W-ACT4PORTAL (docs/process/didle-0.1.8-group1-cards-2026-12-10.md)"
branch: agent/w-act4
lane: next
verified: U
owns:
  - "internal/saves/progress.go"
  - "internal/saves/saves_test.go"
  - "internal/cheat/save_progress.go"
  - "internal/task/act4.go"
  - "internal/task/act45_test.go"
  - "cmd/d2bot/objects.go"
  - "cmd/d2bot/objects_room_test.go"
  - "internal/quest/hops.go"
  - "internal/quest/hops_act4_test.go"
  - "internal/bot/campsim_objects_test.go"
  - "docs/saves.md"
  - "docs/act5.md"
exclusive: []
contracts: []
evidence: "unit tests with fakes (Paladin and Sorceress rows); effcfg --app --check prints bfaf8094fdc6; no live game"
result: "Word 26 = terrors_end and 27 = hellforge in saves (V run decomp73). The A4->A5 hop is one step: Talk on Tyrael (the plain Talk row, which plays the greeting that makes portal 566, V run decomp75 Q5-Q6; the row Travel to Harrogath exists only with word 28 bit 0) then a click on object 566 (objSpecs row, objLeave; hops.go row gets KUseObject). Deviation from the card: one step instead of two nodes, because nothing reads that the talk happened and a restart at every node would loop on the talk. Not verified live; drill.act4.hop is the live check. Build-independent. Red-before (scratch worktree off origin/main, new tests only, compiled unchanged, run with go test -p 1): FAIL on old code: TestAct4QuestWordsFollowGameExe (class 3 and 1: word 26 = 0x2001 gave terrors_end false hellforge true), TestAct4HopClicksTheHarrogathPortal (act stays 4, picks row Travel to Harrogath), TestObjSpecsHarrogathPortalIsALeave (spec missing), TestHopA4A5ClicksObject566 (want KPick < KUseObject < KWaitArea, got 2 -1 3). TestAct4HopPortalClickWithoutTalkIsRefused PASSES on old code (it only exercises the fake's guard, not production); strengthened by TestAct4HopTalkThenClickInOneTickAndNoClickAfterFailedTalk (red on old code: one tick log is [talk:Tyrael:harrogath]; and it fails a mutation that clicks after a failed talk)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
W-A4WORDS and W-ACT4PORTAL of the 0.1.8 Group 1 plan. Hash unchanged (Go tables only).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 saves words 26 and 27 swapped; TestAct4QuestWordsFollowGameExe (Paladin, Sorceress) green; docs and comments follow
- [x] #2 the Act 4 hop talks to Tyrael then clicks object 566 (TestAct4HopClicksTheHarrogathPortal, TestAct4HopPortalClickWithoutTalkIsRefused, TestObjSpecsHarrogathPortalIsALeave, TestHopA4A5ClicksObject566)
- [x] #3 effcfg --app --check prints bfaf8094fdc6
- [ ] #4 live check drill.act4.hop (CHEATED setup, mechanics only)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
