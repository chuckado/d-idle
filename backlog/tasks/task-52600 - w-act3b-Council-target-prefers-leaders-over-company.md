---
id: TASK-52600
title: 'w-act3b: Council target prefers the leaders (SU 26, 27, 29) over company units'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-15T20:51:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-5
dependencies: []
priority: medium
ordinal: 52600000
card: "w-act3b"
branch: agent/w-act3b
lane: next
verified: U
evidence: "merged via queue #2854 (commit bf02c14, 2026-12-11); not verified live"
owns:
  - "internal/boss/run.go"
  - "internal/boss/script.go"
  - "internal/boss/act3.go"
  - "internal/boss/act3_test.go"
  - "cmd/d2bot/objects.go"
  - "cmd/d2bot/objects_stairs_test.go"
  - "internal/task/act3.go"
  - "internal/task/act3_test.go"
  - "internal/bot/campsim_objects_test.go"
  - "backlog/tasks/task-42500 - w-act3-Council-roster-345-345-346-and-the-Durance-stairs-click.md"
exclusive: []
contracts: []
result: "runner.find prefers alive units whose super unique number is in Match.Prefer (Council leaders SU 26, 29 class 345 and 27 class 346, table councilLeaders in act3.go); company units are the fallback. Test TestCouncilPicksLeaderOverCompany (three scripts, leader and company of the same class, plus dead-leader fallback). RED-BEFORE at runtime on the old run.go (Prefer not read, first alive class match wins): FAIL TestCouncilPicksLeaderOverCompany High Council: picked ID 1 (company), want the leader (ID 2). Not verified live. Hash unchanged (no knob touched)."
---

---

## Description

Finding of w-act3 (TASK-42500): company units of class 345/346 carry no quest record 0x13; pick leaders first.

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 find prefers leaders over company, tested red-before
- [x] #2 effcfg hash bfaf8094fdc6, preflight-local clean
<!-- AC:END -->
