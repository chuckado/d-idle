---
id: TASK-74642
title: >-
  uicharsfix: rename card 74626 to uicharsui so the duplicate card id check
  passes on main
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T17:16:00Z'
updated_date: '2026-12-16T17:50:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: high
ordinal: 68877000
result: "card 74626 renamed to uicharsui (key and title prefix); check.py 0 findings; board work, not verified live"
evidence: "python3 -I tools/backlog/check.py: 0 finding(s); preflight clean on agent/uicharsfix"
card: "uicharsfix"
no_milestone: "fix of a coordinator batch error"
branch: agent/uicharsfix
lane: next
verified: U
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: batch agent/board-20261216g (#3398) put card 74626 on main with key uichars, which Done card 876 already uses; check.py FAILs on main. Title and card key renamed to uicharsui as lane-ui's branch does.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 python3 -I tools/backlog/check.py reports 0 findings on main
<!-- AC:END -->
