---
id: TASK-74645
title: 'mercfieldsui: the Hero merc line reads name, level, life and maxLife'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T17:48:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74643
  - TASK-74644
priority: low
ordinal: 68880000
card: "mercfieldsui"
branch: agent/mercfieldsui
lane: next
verified: U
owns:
  - "ui/lib/panels/merc_bar.dart"
  - "ui/test/merc_bar_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: follow-up of uimercwords (TASK-74639). Depends on mercfieldsbot and mercfieldsapi; build against a fixture under ui/test/fixtures marked with the api card id until they merge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 merc_bar.dart reads name, level, life and maxLife (also accepts the life_max spelling uimercwords parses today) and shows 'Rogue  Lv 12  Life 150/200'; the fallback line stays when absent
- [ ] #2 Test with a fixture reply that carries the fields; ui/tools/wirecheck.py green
<!-- AC:END -->
