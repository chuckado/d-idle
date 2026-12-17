---
id: TASK-1454
title: 'bundleuserdir: didle launcher sets D2D_USER_DIR=<bundle>/data on every OS'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-01T11:18:00Z'
labels:
  - bot
  - feature
  - lane-ship
dependencies: []
priority: medium
ordinal: 679000
card: "bundleuserdir"
no_milestone: "standalone bundle follow-up"
branch: agent/bundleuserdir
lane: next
result: "Plan sets D2D_USER_DIR=<abs bundle>/data on all OSes; HasSave looks in data/save only; a hero in the old Documents/macOS/XDG places exits 64 with a move message. Offline tests only (go test -p 1 ./cmd/didlebundle, GOOS=windows go vet); NOT verified live: needs a Windows drill on the test PC."
evidence: "go test -p 1 ./cmd/didlebundle: TestHasSave, TestRunRefusesHeroInLegacyFolder, TestRunLoadsHeroInDataSave, TestPlanSetsUserDir; NOT verified live, needs Windows drill on the test PC"
partial: true
partial_reason: "the Windows drill is scheduled after merge"
owns:
  - "cmd/didlebundle/"
  - "docs/standalone-windows.md"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Plan sets absolute D2D_USER_DIR=<bundle>/data for d2d on all OSes
- [x] #2 HasSave looks in data/save; legacy hero in old place refuses with exit 64
- [ ] #3 Docs updated; Windows drill on the test PC
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
