---
id: TASK-27541
title: >-
  bossnotes57: correct Andariel boss notes and flag unverified values (decomp57
  B1-B4), no behaviour change
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T14:32:00Z'
updated_date: '2026-12-15T20:42:00Z'
labels:
  - bot
  - chore
milestone: m-25
dependencies: []
priority: medium
ordinal: 27361000
card: "bossnotes57"
branch: agent/andyfix
lane: next
verified: U
evidence: "merged via queue #2658 (commit 1851e83, 2026-12-10); not verified live"
result: "Corrected the wrong she-runs-at-8 note text (encounters.json) and flagged Kite cadence, RaisedAdds and PreAntidoteBelow as UNVERIFIED/WRONG BASIS (decomp57 B2 B3 B4) with comments only; no decision value changed, effcfg hash bfaf8094fdc6 before and after, boss tests pass. Not run live."
owns:
  - "internal/boss/act1.go"
  - "internal/boss/encounters.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Comments and note text corrected; no decision value changed
- [x] #2 effcfg hash bfaf8094fdc6 unchanged, boss tests pass
<!-- AC:END -->
