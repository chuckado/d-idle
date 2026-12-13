---
id: TASK-74346
title: 'flprogress: progress sparkline and hero stats'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T00:11:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 68731000
card: "flprogress"
no_milestone: "owner decided Flutter 2026-12-10; native UI week one"
branch: agent/uiprogress
lane: next
verified: U
owns:
  - "ui/lib/panels/progress_panel.dart"
  - "ui/lib/state/progress_model.dart"
  - "ui/test/progress_test.dart"
  - "ui/test/progress_golden_test.dart"
  - "ui/test/fixtures/history.json"
  - "ui/test/fixtures/points.json"
  - "ui/lib/panels/live.dart"
  - "ui/lib/app.dart"
  - "ui/test/goldens/macos/progress_panel.png"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Progress sparkline from /api/history samples (lv, xp)
- [ ] #2 Hero attributes and points to spend from /api/hero stats.attrs and /api/hero/points
- [ ] #3 mac.sh check exit 0, widget tests, golden on the Mac
- [ ] #4 Live-bot smoke on the M4 confirms the real reply shapes
<!-- AC:END -->
