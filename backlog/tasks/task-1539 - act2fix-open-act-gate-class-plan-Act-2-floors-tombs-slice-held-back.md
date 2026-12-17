---
id: TASK-1539
title: 'act2fix: open-act gate, class-plan Act 2 floors, tombs slice held back'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T04:33:00Z'
updated_date: '2026-12-03T05:12:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 710000
card: "act2fix"
no_milestone: "follow-up of palact2data review"
branch: agent/act2fix
lane: next
owns:
  - "internal/bot/goal.go"
  - "internal/bot/goal_acts_test.go"
  - "internal/bot/povertyfarm.go"
  - "internal/bot/resource.go"
  - "internal/bot/levelplanact2_test.go"
  - "internal/plandata/levelplan-normal.json"
  - "docs/research/areamon-act2.md"
exclusive: []
contracts: []
result: "Offline only, not verified live. allowedActs offers an act past the hero's own only when its town waypoint is active; fieldsOfAct and starveStepEx read the hero's class steps; tal_rasha_tombs slice held back; Act 1 picks and floors byte-identical (probe, 180 lines, both classes). Build-specific data: Paladin slices in levelplan-normal.json. Not changed: nits 6-8."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 allowedActs offers an act only when opened
- [x] #2 fieldsOfAct/starveStepEx read class steps
- [x] #3 tombs slice held back
- [x] #4 Act 1 probe unchanged
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
