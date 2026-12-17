---
id: TASK-1542
title: 'bossstage2: Diablo and Mephisto staging rows, five-boss staging doc'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T04:47:00Z'
updated_date: '2026-12-03T05:27:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 710000
card: "bossstage2"
branch: agent/bossstage2
result: "Offline only, not verified live. Diablo stub (area 108) and refined Mephisto stub (area 102, primary wave room, alt just inside) in encounters.json, Stage.Alt field, stub validation tests, doc with per-boss lab-must-verify list."
lane: next
owns:
  - "internal/boss/"
  - "docs/boss-staging.md"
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
- [x] #1 encounters.json has Diablo stub and refined Mephisto stub, tests accept them
- [x] #2 docs/boss-staging.md covers five bosses with lab-must-verify list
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
