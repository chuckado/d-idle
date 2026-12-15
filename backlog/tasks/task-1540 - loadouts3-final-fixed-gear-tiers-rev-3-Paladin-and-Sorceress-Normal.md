---
id: TASK-1540
title: 'loadouts3: final fixed gear tiers rev 3 (Paladin and Sorceress, Normal)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T04:36:00Z'
updated_date: '2026-12-03T06:41:00Z'
labels:
  - docs
  - research
milestone: m-6
dependencies: []
priority: medium
ordinal: 697000
card: "loadouts3"
result: "docs/research/fixed-loadouts-rev3-2026-12-04.md: final Paladin and Sorceress T10/T18/T24/T30 Normal kits (give by base code only where deterministic), dropped items, Andariel poison answers, merc/belt, verify list, proposed JSON in data/research/geartiers-rev3/. Docs and data only, not verified live."
branch: agent/loadouts3
lane: next
owns:
  - "docs/research/"
  - "data/gearTiers/"
  - "data/research/"
exclusive: []
contracts: []
evidence: "docs/research/ on origin/main"
verified: U
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: gearsetup2 needs one final deterministic table. Done when: doc and proposed JSON committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rev 3 doc reconciles rev 2, gear-sources and user direction
- [x] #2 proposed JSON for data/gearTiers given in doc and data/research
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
