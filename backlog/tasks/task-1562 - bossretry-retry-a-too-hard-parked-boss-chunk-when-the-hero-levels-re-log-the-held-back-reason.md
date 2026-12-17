---
id: TASK-1562
title: >-
  bossretry: retry a too-hard parked boss chunk when the hero levels, re-log the
  held-back reason
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T12:17:00Z'
updated_date: '2026-12-03T12:52:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 715000
card: "bossretry"
branch: agent/bossretry
lane: next
owns:
  - "internal/questboard/"
  - "internal/bot/questauto.go"
  - "data/questboard/resume.json"
exclusive: []
contracts: []
result: "hold_timeout parks lift after resume.json levelGain levels (Run.ParkLevel stamped by ResumeTick; default 0 = timer only; shipped hold_timeout row levelGain 1); openWhy re-logs the held-back reason while a chunk is open. Offline tests only, not verified live. Kit (merc/torso) improvement is not a trigger yet."
evidence: "internal/questboard/bossretry_test.go; docs/probes/andariel-earned-retreat-2026-12-03.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the Andariel earned run (docs/probes/andariel-earned-retreat-2026-12-03.md) parked Blood Raven with hold_timeout at clvl 10 and never retried it, so no free merc and no Andariel start; the held-back reason also froze while a chunk was open. Done when: a hold_timeout park lifts after levelGain levels (data, resume.json) and the reason is re-logged on change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A hold_timeout park lifts after the data-driven level gain (resume.json levelGain), two-class test
- [x] #2 The held-back reason is logged again when an open or parked chunk changes
- [x] #3 go vet and the tests of questboard and bot pass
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

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
