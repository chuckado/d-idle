---
id: TASK-74312
title: >-
  flsettings: read-only Flutter Settings section (update status, Check now,
  config summary)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T14:22:00Z'
updated_date: '2026-12-15T21:18:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 68720000
card: "flsettings"
no_milestone: "owner decided Flutter 2026-12-10; native UI week one"
branch: agent/uisettings
lane: next
verified: U
evidence: "merged via queue #3106 (commit 8c2d957, 2026-12-12); not verified live"
result: "Read-only Settings panel (ui/lib/panels/settings.dart): connection, version, update status/settings, Check now (POST /api/update/check on click only), config summary; 11 widget tests; mac.sh check green (149 tests). Not run against the live bot. TODO needs Go: channel and data-dir fields."
owns:
  - "ui/lib/panels/settings.dart"
  - "ui/test/settings_test.dart"
  - "ui/lib/app.dart"
  - "ui/test/shell_test.dart"
  - "ui/test/wire_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Slice one. TODO (not this slice, needs Go): additive channel and data-dir fields on /api/update/status and /api/config.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Settings section shows connection, version, update status and settings, config summary read-only
- [x] #2 Check now posts /api/update/check only on click, disabled while running
- [x] #3 Widget tests: loading, empty, error, success, check flow, disabled while running
- [x] #4 ui/tools/mac.sh check green; gates.sh numbers reported
<!-- AC:END -->
