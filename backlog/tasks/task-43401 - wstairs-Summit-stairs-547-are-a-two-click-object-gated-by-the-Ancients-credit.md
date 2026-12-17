---
id: TASK-43401
title: 'wstairs: Summit stairs 547 are a two-click object gated by the Ancients credit'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T22:01:00Z'
updated_date: '2026-12-15T20:53:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 42101000
card: "wstairs"
no_milestone: "Group 1 card W-STAIRS of the 0.1.8 plan"
branch: agent/w-stairs
lane: next
verified: U
evidence: "merged via queue #2875 (commit 699323b, 2026-12-11); not verified live"
result: "Stairs 547 are now an operable two-click leave object: boss.CrossLeaveObject (data row SummitStairs, 120 to 128) runs after the Ancients kill in Act45Runner, refusal is ErrStairsShut (no credit; the game decides, D72 Q4/Q6). Fakes only, Paladin and Sorceress, 3 tests red at runtime on old code (TestAncientsKillThenStairsCrossing: area 120 after kill; ...RefusedWithoutCredit: no error; ...AlreadyOpenTakesOneClick: uses []). Not verified live. effcfg stays bfaf8094fdc6; nav transitions JSON is NOT hashed (a note edit to act5.json left the hash unchanged; file left untouched). U: the next step (home2 from area 128) after the crossing."
owns:
  - "internal/boss/summit.go"
  - "internal/boss/summit_test.go"
  - "internal/boss/act45.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 CrossLeaveObject clicks 547 twice and waits for area 128; refusal is ErrStairsShut
- [x] #2 Paladin and Sorceress tests red on old code
- [x] #3 effcfg hash bfaf8094fdc6 unchanged
<!-- AC:END -->
