---
id: TASK-74345
title: 'flgates2: all-section idle gates and blessed pixel reference'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T00:11:00Z'
labels:
  - watch
  - feature
milestone: m-19
dependencies: []
priority: medium
ordinal: 68731000
card: "flgates2"
branch: agent/uigates2
lane: next
verified: U
owns:
  - "ui/tools"
  - "ui/lib/main.dart"
  - "ui/lib/app.dart"
  - "ui/lib/panels/shell.dart"
  - "ui/test/initial_section_test.dart"
  - "docs/research/data/bake-flutter"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 DIDLE_INITIAL_SECTION opens any section; unknown name falls back to live and is logged; dart test fails on a stub
- [ ] #2 gates.sh gates focused/unfocused CPU and RSS for every section; a section that did not run is FAIL; --fast = live + vault
- [ ] #3 pixel reference blessed for the current UI after eyeballing the screenshots; per-section pixel rows INFO only
- [ ] #4 full gates.sh run, per-section table in result
<!-- AC:END -->
