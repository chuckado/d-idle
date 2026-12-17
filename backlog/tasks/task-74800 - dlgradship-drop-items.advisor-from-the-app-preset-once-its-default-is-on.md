---
id: TASK-74800
title: 'dlgradship: drop items.advisor from the app preset once its default is on'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-17T05:44:00Z'
labels:
  - bot
  - chore
  - lane-ship
dependencies:
  - TASK-74799
priority: low
ordinal: 68948000
card: "dlgradship"
no_milestone: "dark-launch ledger fix (owner decision 2026-12-16)"
branch: agent/dlgradship
lane: next
ship: on
evidence: go test -p 1 ./internal/apppreset
verified: U
owns:
  - "internal/apppreset/apppreset.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-16 part 3, ship-lane half. Only if dlgradbot graduates items.advisor; otherwise close as not needed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 internal/apppreset/apppreset.go no longer lists items.advisor if dlgradbot made 1 the code default (a preset line equal to the default is dropped); apppreset tests pass
- [ ] #2 tools/preflight-local.sh clean
<!-- AC:END -->
