---
id: TASK-74327
title: 'flhealth: Live health lights'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T16:39:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 68723000
card: "flhealth"
no_milestone: "owner decided Flutter 2026-12-10; native UI week one"
branch: agent/uihealth
lane: next
verified: U
evidence: "merged via queue #3125 (commit 7988cda, 2026-12-12); not verified live"
result: "Live health strip (five lights from /api/glance health.*; resists, defense, damage from /api/hero stats when present); 5 widget tests; mac.sh check exit 0 (163 tests, format 0 changed, No issues found); 7 goldens regenerated on the Mac. Not run against the live bot."
owns:
  - "ui/lib/panels/health_strip.dart"
  - "ui/lib/state/health_model.dart"
  - "ui/test/health_strip_test.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/data/models.dart"
  - "ui/test/goldens/macos"
exclusive: []
contracts: []
updated_date: '2026-12-14 20:11'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Live shows five health lights from /api/glance health.* and resists, defense and damage from /api/hero stats
- [x] #2 Missing keys render unknown or nothing, widget tests pass, ui/tools/mac.sh check clean
<!-- AC:END -->
