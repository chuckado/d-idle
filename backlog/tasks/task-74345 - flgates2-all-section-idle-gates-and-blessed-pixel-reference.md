---
id: TASK-74345
title: 'flgates2: all-section idle gates and blessed pixel reference'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T00:11:00Z'
updated_date: '2026-12-15T21:22:00Z'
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
evidence: "merged via queue #3149 (commit 49ec6fb, 2026-12-13); verified live"
owns:
  - "ui/tools"
  - "ui/lib/main.dart"
  - "ui/lib/app.dart"
  - "ui/lib/panels/shell.dart"
  - "ui/test/initial_section_test.dart"
  - "docs/research/data/bake-flutter"
exclusive: []
result: "DIDLE_INITIAL_SECTION (runtime env or dart-define; unknown gives live plus a stderr line) opens any section. gates.sh now gates focused and unfocused CPU and RSS for all six sections (a section that did not run is FAIL; --fast = live + vault, 15 s settle, 10 s window). Full run on the lab Mac: RESULT PASS, all 18 hard rows pass (max CPU 1.93 pct journal focused, max RSS 139.8 MB). Pixel reference bake-flutter-live.png blessed for the six-section UI (was 99 pct off) after eyeballing the screenshots; five new INFO refs gates-<section>.png. mac.sh gained UI_MAC_DIR and UI_FAKE_PORT because the shared Mac dir was clobbered by another agent's sync. Verified live on the Mac, not on a real bot."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the idle gates only measured the default section. Done when: every section has focused/unfocused CPU and RSS gates and the pixel reference matches the current UI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 DIDLE_INITIAL_SECTION opens any section; unknown name falls back to live and is logged; dart test fails on a stub
- [x] #2 gates.sh gates focused/unfocused CPU and RSS for every section; a section that did not run is FAIL; --fast = live + vault
- [x] #3 pixel reference blessed for the current UI after eyeballing the screenshots; per-section pixel rows INFO only
- [x] #4 full gates.sh run, per-section table in result
<!-- AC:END -->
