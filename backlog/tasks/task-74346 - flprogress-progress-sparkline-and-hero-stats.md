---
id: TASK-74346
title: 'flprogress: progress sparkline and hero stats'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T00:11:00Z'
updated_date: '2026-12-15T21:21:00Z'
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
evidence: "merged via queue #3142 (commit 7853e88, 2026-12-13); not verified live"
result: "Progress sparkline (xp over /api/history samples; falls back to xpPerHour of /api/hero) plus attributes (hero stats.attrs) and points to spend (/api/hero/points statPoints, skillPoints) in the Live view; /api/hero has no skill list so none shown. 8 widget tests plus a golden regenerated on the Mac; mac.sh check exit 0 (202 tests, format 0 changed, No issues found). M4 smoke: real replies read; /api/history was empty (senses locked) so the sparkline showed the fallback; not rendered against the live bot."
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
- [x] #1 Progress sparkline from /api/history samples (lv, xp)
- [x] #2 Hero attributes and points to spend from /api/hero stats.attrs and /api/hero/points
- [x] #3 mac.sh check exit 0, widget tests, golden on the Mac
- [x] #4 Live-bot smoke on the M4 confirms the real reply shapes (shapes only: curl of the three routes; no pixel shot)
<!-- AC:END -->
