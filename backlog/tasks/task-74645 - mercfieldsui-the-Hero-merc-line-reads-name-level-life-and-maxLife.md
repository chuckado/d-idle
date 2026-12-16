---
id: TASK-74645
title: 'mercfieldsui: the Hero merc line reads name, level and lifePct'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T17:48:00Z'
updated_date: '2026-12-16T21:15:00Z'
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
result: "merged, not verified live: merc line shows name, Lv and Life percent from lifePct"
evidence: "flutter test test/merc_bar_test.dart test/hero_lines_test.dart test/hero_panel_golden_test.dart green; wirecheck 0 UNPINNED"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: follow-up of uimercwords (TASK-74639). The merged API (mercfieldsapi, mercfieldsbot; V internal/watch/mercapi.go) sends on /api/merc: name (may be empty), level, lifePct (0-100, 0 for a dead merc) and kind (hireling type), each omitted when not read and all omitted when state is none. It does not send life/life_max.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 merc_bar.dart shows name (kind, then 'Mercenary', when empty), 'Lv N' and 'Life P%' from lifePct, e.g. 'Kashya  Lv 12  Life 75%'; the old life/life_max spelling still parses; absent fields are left out and the fallback line stays
- [x] #2 Tests in merc_bar_test.dart cover the lifePct wire, the empty-name fallback and a dead 0 percent; ui/tools/wirecheck.py green
<!-- AC:END -->
