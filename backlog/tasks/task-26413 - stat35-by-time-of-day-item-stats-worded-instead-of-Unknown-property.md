---
id: TASK-26413
title: 'stat35: by-time-of-day item stats worded instead of Unknown property'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T13:16:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: medium
ordinal: 26101000
card: "stat35"
no_milestone: "small tooltip fix"
branch: agent/stat35
lane: next
owns:
  - "internal/data/statdesc.go"
  - "internal/data/statdesc_test.go"
  - "internal/data/statdesc_real_test.go"
exclusive: []
contracts: []
result: "Closed by owner popup 2026-12-12 (all criteria evidenced on main): descfunc 17 and 18 (35 item_*_bytime stats) now worded with the ModStre9d..g tag; a real-install sweep finds no other Unknown property for any stat reachable from uniques, sets, runewords or spawnable affixes. Offline only, not verified live."
evidence: "internal/data/statdesc.go:255 (case 17, 18) and :317 (ModStre9d..g); internal/data/statdesc_real_test.go; merge eaaecd30e"
verified: offline
closed_by: owner popup 2026-12-12
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 descfunc 17 and 18 worded from ModStre9d..g
- [x] #2 table-driven and real-install tests; droppable-stat sweep
<!-- AC:END -->
