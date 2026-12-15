---
id: TASK-1575
title: 'stagefix: clearinv before staged gear tier, act gate stall log'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T20:54:00Z'
updated_date: '2026-12-03T21:33:00Z'
labels:
  - bot
  - bug
  - unverified-live
dependencies: []
priority: medium
ordinal: 721000
card: "stagefix"
no_milestone: "follow-up of earnedandy"
branch: agent/stagefix
result: "Offline: gear tier seeds now start with a ledgered debug clearinv (SETUP-EQUIPPED kept); the bot logs every change of unmet act gate items. NOT verified live (no staged Proving Ground seed run)."
evidence: "internal/bot/actgate_test.go TestActGateLogsEachChange; cmd/d2scenario TestApplySeedsGearTierClearsThePackFirst"
lane: next
owns:
  - "internal/scenario/setup.go"
  - "internal/scenario/geartier_test.go"
  - "cmd/d2scenario/seed.go"
  - "cmd/d2scenario/seed_test.go"
  - "internal/bot/actgate.go"
  - "internal/bot/actgate_test.go"
  - "internal/bot/questboard.go"
  - "tools/provingground/golden/setup-played.tsv"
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
- [x] #1 BuildSetup emits a ledgered clearinv seed before the tier gives (SETUP-EQUIPPED kept)
- [x] #2 act gate logs each change of unmet gate items
- [ ] #3 live staged seed proves give succeeds after clearinv (live)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
